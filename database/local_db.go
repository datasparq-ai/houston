package database

import (
	"fmt"
	"strings"
	"sync"
)

// LocalDatabase is an in memory database for development and testing purposes only. A single mutex is used per key to
// ensure that mission updates are transactional. This impacts performance when there are multiple users.
type LocalDatabase struct {
	Database
	mu  sync.RWMutex // guards the kv and mux maps themselves
	kv  map[string]map[string]string
	mux map[string]*sync.RWMutex
}

func NewLocalDatabase() *LocalDatabase {
	d := LocalDatabase{kv: make(map[string]map[string]string), mux: make(map[string]*sync.RWMutex)}
	return &d
}

// lookup returns the fields and mutex for the key specified, along with a boolean to say whether the key exists
func (d *LocalDatabase) lookup(key string) (map[string]string, *sync.RWMutex, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	m, ok := d.kv[key]
	return m, d.mux[key], ok
}

func (d *LocalDatabase) Ping() error {
	return nil
}

func (d *LocalDatabase) CreateKey(key string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.kv[key] = make(map[string]string)
	d.mux[key] = &sync.RWMutex{}
	return nil
}

func (d *LocalDatabase) DeleteKey(key string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.kv, key)
	delete(d.mux, key)
	return nil
}

func (d *LocalDatabase) Set(key string, field string, value string) error {
	m, mu, ok := d.lookup(key)
	if !ok {
		return fmt.Errorf("key '%v' not found", key)
	}
	mu.Lock()
	defer mu.Unlock()
	m[field] = value
	return nil
}

// Get returns the value for the key and field specified, along with a boolean to say whether that key and value exist
func (d *LocalDatabase) Get(key string, field string) (string, bool) {
	m, mu, ok := d.lookup(key)
	if !ok {
		return "", ok
	}
	mu.RLock()
	defer mu.RUnlock()
	val, ok := m[field]
	return val, ok
}

// Delete returns true if the field specified was successfully deleted or did not exist
func (d *LocalDatabase) Delete(key string, field string) bool {
	m, mu, ok := d.lookup(key)
	if !ok {
		return false // key does not exist
	}
	mu.Lock()
	defer mu.Unlock()
	delete(m, field)
	return true
}

func (d *LocalDatabase) List(key, prefix string) ([]string, error) {
	m, mu, ok := d.lookup(key)
	if !ok {
		return []string{}, fmt.Errorf("key '%v' not found", key)
	}
	mu.RLock()
	defer mu.RUnlock()
	var fieldList []string
	for field := range m {
		if strings.HasPrefix(field, prefix) {
			fieldList = append(fieldList, field)
		}
	}
	return fieldList, nil
}

func (d *LocalDatabase) ListKeys() ([]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var keyList []string
	for key := range d.kv {
		keyList = append(keyList, key)
	}
	return keyList, nil
}

func (d *LocalDatabase) DoTransaction(transactionFunc func(string) (string, error), key string, field string) error {
	m, mu, ok := d.lookup(key)
	if !ok {
		return fmt.Errorf("key '%v' not found", key)
	}
	mu.Lock()
	defer mu.Unlock()

	// if field doesn't exist, we will continue with value = ""
	value := m[field]

	var err error
	value, err = transactionFunc(value)

	if err != nil {
		return err
	}
	m[field] = value
	return err
}

func (d *LocalDatabase) Health() error {
	// not implemented for local database
	return nil
}
