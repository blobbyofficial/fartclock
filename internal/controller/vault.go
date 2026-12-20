package controller

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/discovery"

	winplatform "github.com/blobbyofficial/fartclock/internal/platform/windows"
)

const (
	vaultVersion = 1
	maxVaultBytes = 4 << 20
)

type SavedHost struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Address string `json:"address"`
	HTTPSPort int `json:"httpsPort"`
	TLSName string `json:"tlsName"`
	Fingerprint string `json:"fingerprint"`
	Token string `json:"token"`
}

type Vault struct {
	Version int `json:"version"`
	Hosts []SavedHost `json:"hosts"`
}

func NewVault() *Vault { return &Vault{Version:vaultVersion, Hosts:[]SavedHost{}} }

func DefaultVaultPath() (string,error) {
	base,err:=os.UserConfigDir()
	if err!=nil{return "",fmt.Errorf("resolve per-user FartClock config directory: %w",err)}
	return filepath.Join(base,"FartClock","Villain","controller-vault.bin"),nil
}

func LoadVault(filePath string) (*Vault,error) {
	vault, err := loadVaultFile(filePath)
	backupPath := filePath + ".bak"
	if err == nil {
		// A valid primary wins. Any backup is a stale copy left by an
		// interrupted cleanup, so it can no longer be the only good vault.
		_ = os.Remove(backupPath)
		return vault, nil
	}

	backup, backupErr := loadVaultFile(backupPath)
	if backupErr == nil {
		if !errors.Is(err, os.ErrNotExist) {
			if _, preserveErr := preserveCorruptVault(filePath); preserveErr != nil {
				return nil, fmt.Errorf("recover protected controller vault; preserve invalid primary: %w", preserveErr)
			}
		}
		// If restore fails, the in-memory recovered vault is still safe to
		// use. Keep the backup in place so a later launch can retry recovery.
		if renameErr := os.Rename(backupPath, filePath); renameErr != nil {
			return backup, nil
		}
		return backup, nil
	}
	if errors.Is(err, os.ErrNotExist) && errors.Is(backupErr, os.ErrNotExist) {
		return NewVault(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read protected controller vault backup: %w", backupErr)
	}
	if !errors.Is(backupErr, os.ErrNotExist) {
		return nil, fmt.Errorf("read protected controller vault: %v (recovery backup also failed: %w)", err, backupErr)
	}
	return nil, fmt.Errorf("read protected controller vault: %w", err)
}

func loadVaultFile(filePath string) (*Vault,error) {
	data,err:=os.ReadFile(filePath)
	if err!=nil{return nil,err}
	if len(data)==0||len(data)>maxVaultBytes{return nil,errors.New("protected controller vault has an invalid size")}
	plaintext,err:=winplatform.UnprotectUserData(data)
	if err!=nil{return nil,fmt.Errorf("unlock controller vault: %w",err)}
	defer zeroBytes(plaintext)
	return decodeVault(plaintext)
}

// preserveCorruptVault keeps a damaged primary file for diagnosis instead of
// overwriting it during recovery. Existing diagnostic copies are never lost.
func preserveCorruptVault(filePath string) (string,error) {
	for suffix:=0;suffix<1000;suffix++ {
		corruptPath:=filePath+".corrupt"
		if suffix>0 { corruptPath=fmt.Sprintf("%s.corrupt.%d",filePath,suffix) }
		_,statErr:=os.Lstat(corruptPath)
		if statErr==nil { continue }
		if !errors.Is(statErr,os.ErrNotExist) { return "",fmt.Errorf("inspect recovery copy %q: %w",corruptPath,statErr) }
		if err:=os.Rename(filePath,corruptPath);err!=nil { return "",fmt.Errorf("preserve invalid vault at %q: %w",corruptPath,err) }
		return corruptPath,nil
	}
	return "",errors.New("could not find an unused corrupt-vault backup filename")
}

// decodeVault accepts exactly one JSON object. A valid prefix followed by
// another JSON value or arbitrary bytes is rejected rather than silently
// ignoring data appended to the protected vault.
func decodeVault(plaintext []byte) (*Vault,error) {
	if len(plaintext)==0||len(plaintext)>maxVaultBytes {
		return nil,errors.New("controller vault has an invalid plaintext size")
	}
	var saved Vault
	decoder:=json.NewDecoder(bytes.NewReader(plaintext))
	decoder.DisallowUnknownFields()
	if err:=decoder.Decode(&saved);err!=nil {
		return nil,fmt.Errorf("decode controller vault: %w",err)
	}
	var trailing json.RawMessage
	if err:=decoder.Decode(&trailing);err!=io.EOF {
		if err==nil{return nil,errors.New("controller vault contains trailing JSON data")}
		return nil,fmt.Errorf("controller vault contains trailing data: %w",err)
	}
	if saved.Version!=vaultVersion||len(saved.Hosts)>128 {
		return nil,errors.New("controller vault has an unsupported version or invalid number of hosts")
	}
	seen:=make(map[string]struct{},len(saved.Hosts))
	for _,host:=range saved.Hosts{
		if err:=validateSavedHost(host);err!=nil{return nil,err}
		if _,ok:=seen[host.ID];ok{return nil,errors.New("controller vault contains duplicate host IDs")}
		seen[host.ID]=struct{}{}
	}
	if saved.Hosts==nil{saved.Hosts=[]SavedHost{}}
	return &saved,nil
}

func (v *Vault) Save(filePath string) error {
	if v==nil||v.Version!=vaultVersion||len(v.Hosts)>128{return errors.New("controller vault is invalid")}
	for _,host:=range v.Hosts{if err:=validateSavedHost(host);err!=nil{return err}}
	plaintext,err:=json.Marshal(v)
	if err!=nil{return err}
	defer zeroBytes(plaintext)
	protected,err:=winplatform.ProtectUserData(plaintext)
	if err!=nil{return fmt.Errorf("protect controller vault with Windows DPAPI: %w",err)}
	if len(protected)==0||len(protected)>maxVaultBytes{return errors.New("protected controller vault has an invalid size")}
	if err:=os.MkdirAll(filepath.Dir(filePath),0o700);err!=nil{return err}
	file,err:=os.CreateTemp(filepath.Dir(filePath),".controller-vault-*")
	if err!=nil{return err}
	tmp:=file.Name()
	defer os.Remove(tmp)
	if err:=file.Chmod(0o600);err!=nil{_ = file.Close();return err}
	if _,err:=file.Write(protected);err!=nil{_ = file.Close();return err}
	if err:=file.Sync();err!=nil{_ = file.Close();return err}
	if err:=file.Close();err!=nil{return err}
	if err:=replaceVaultFile(tmp,filePath);err!=nil{return err}
	return nil
}

// replaceVaultFile uses a same-directory backup because Windows does not
// reliably replace an existing destination with os.Rename. A failed second
// rename restores the previous vault before returning the error.
func replaceVaultFile(tmp,filePath string) error {
	backupPath:=filePath+".bak"
	if _,err:=os.Lstat(backupPath);err==nil {
		return errors.New("a controller vault recovery backup already exists; restart Villain to recover it before saving")
	} else if !errors.Is(err,os.ErrNotExist) {
		return fmt.Errorf("inspect controller vault recovery backup: %w",err)
	}
	if _,err:=os.Lstat(filePath);errors.Is(err,os.ErrNotExist) {
		return os.Rename(tmp,filePath)
	} else if err!=nil {
		return fmt.Errorf("inspect current controller vault: %w",err)
	}
	if err:=os.Rename(filePath,backupPath);err!=nil {
		return fmt.Errorf("prepare controller vault replacement: %w",err)
	}
	if err:=os.Rename(tmp,filePath);err!=nil {
		if rollbackErr:=os.Rename(backupPath,filePath);rollbackErr!=nil {
			return fmt.Errorf("replace controller vault failed: %v; restoring previous vault also failed: %w",err,rollbackErr)
		}
		return fmt.Errorf("replace controller vault: %w",err)
	}
	// The new primary is complete. If backup cleanup fails, LoadVault will
	// prefer the valid primary and remove the stale backup on next launch.
	_ = os.Remove(backupPath)
	return nil
}

func (v *Vault) Upsert(host SavedHost) error {
	if err:=validateSavedHost(host);err!=nil{return err}
	for i:=range v.Hosts{
		if v.Hosts[i].ID==host.ID{v.Hosts[i]=host;sort.Slice(v.Hosts,func(a,b int)bool{return strings.ToLower(v.Hosts[a].Name)<strings.ToLower(v.Hosts[b].Name)});return nil}
	}
	if len(v.Hosts)>=128{return errors.New("controller vault has reached the 128-host limit")}
	v.Hosts=append(v.Hosts,host)
	sort.Slice(v.Hosts,func(a,b int)bool{return strings.ToLower(v.Hosts[a].Name)<strings.ToLower(v.Hosts[b].Name)})
	return nil
}

func (v *Vault) Find(id string) (SavedHost,bool) {
	for _,host:=range v.Hosts{if host.ID==id{return host,true}}
	return SavedHost{},false
}

func (v *Vault) Remove(id string) bool {
	for i:=range v.Hosts{
		if v.Hosts[i].ID==id{v.Hosts=append(v.Hosts[:i],v.Hosts[i+1:]...);return true}
	}
	return false
}

func SavedHostFromAdvertisement(ad discovery.Advertisement, fingerprint, token string) SavedHost {
	return SavedHost{ID:ad.ID,Name:ad.Name,Address:ad.Host,HTTPSPort:ad.HTTPSPort,TLSName:ad.TLSName,Fingerprint:fingerprint,Token:token}
}

func (h SavedHost) Advertisement() discovery.Advertisement {
	return discovery.Advertisement{
		ID:h.ID,Name:h.Name,Host:h.Address,HTTPPort:config.DefaultHTTPPort,
		HTTPSPort:h.HTTPSPort,TLSName:h.TLSName,TLSFingerprint:h.Fingerprint,
	}
}

func validateSavedHost(host SavedHost) error {
	if len(host.ID)==0||len(host.ID)>128{return errors.New("saved host identity is invalid")}
	for _,r:=range host.ID{if !((r>='a'&&r<='z')||(r>='A'&&r<='Z')||(r>='0'&&r<='9')||r=='-'||r=='_'){return errors.New("saved host identity contains invalid characters")}}
	if strings.TrimSpace(host.Name)==""||len([]rune(host.Name))>64{return errors.New("saved host name is invalid")}
	if net.ParseIP(host.Address)==nil{return errors.New("saved host address is invalid")}
	if host.HTTPSPort<1024||host.HTTPSPort>65535{return errors.New("saved host HTTPS port is invalid")}
	if host.TLSName==""||host.TLSName!=discovery.HostnameForID(host.ID){return errors.New("saved host TLS identity does not match its installation ID")}
	if len(host.Fingerprint)!=64{return errors.New("saved host certificate fingerprint is invalid")}
	if _,err:=hex.DecodeString(host.Fingerprint);err!=nil{return errors.New("saved host certificate fingerprint is invalid")}
	if len(host.Token)<32||len(host.Token)>128{return errors.New("saved controller credential is invalid")}
	return nil
}

func zeroBytes(data []byte){for i:=range data{data[i]=0}}
