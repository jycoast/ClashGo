package systemproxy

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"

	"clashgo/internal/storage"
)

type proxyValue struct {
	Exists bool
	Number uint32
	Text   string
}

type proxyState map[string]proxyValue

type proxyBackup struct {
	Before proxyState
	Owned  proxyState
}

type proxyDriver interface {
	Read() (proxyState, error)
	Write(proxyState) error
}

type Manager struct {
	path   string
	driver proxyDriver
}

func (p *Manager) Pending() bool { _, err := os.Stat(p.path); return err == nil }

func (p *Manager) Enable(port string) error {
	if p.Pending() {
		return errors.New("存在代理恢复记录，请先恢复系统代理")
	}
	before, err := p.driver.Read()
	if err != nil {
		return err
	}
	owned := proxyState{"ProxyEnable": {Exists: true, Number: 1}, "ProxyServer": {Exists: true, Text: "127.0.0.1:" + port}, "ProxyOverride": {Exists: true, Text: "localhost;127.*;[::1];<local>"}, "AutoConfigURL": {}}
	if err = storage.WriteJSON(p.path, proxyBackup{before, owned}); err != nil {
		return err
	}
	if err = p.driver.Write(owned); err != nil {
		if rollback := p.driver.Write(before); rollback != nil {
			return errors.Join(err, rollback)
		}
		_ = os.Remove(p.path)
		return err
	}
	return nil
}

func (p *Manager) Restore() error {
	data, err := os.ReadFile(p.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var b proxyBackup
	if err = json.Unmarshal(data, &b); err != nil {
		return err
	}
	current, err := p.driver.Read()
	if err != nil {
		return err
	}
	// The settings form one unit. A changed server with an unchanged enable
	// flag belongs to another app too; do not disable its proxy on exit.
	if reflect.DeepEqual(current, b.Owned) {
		if err = p.driver.Write(b.Before); err != nil {
			return err
		}
	}
	return os.Remove(p.path)
}

func New(path string) *Manager { return &Manager{path: path, driver: systemProxy{}} }
func (p *Manager) IsEnabled(port string) (bool, error) {
	state, err := p.driver.Read()
	if err != nil {
		return false, err
	}
	return state["ProxyEnable"].Number == 1 && state["ProxyServer"].Text == "127.0.0.1:"+port, nil
}
