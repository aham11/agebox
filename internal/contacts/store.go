package contacts

import (
	"encoding/json"
	"os"
)

type Store struct {
	Path string
}

func (s Store) load() (map[string]string, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	var contacts map[string]string
	if err := json.Unmarshal(data, &contacts); err != nil {
		return nil, err
	}
	return contacts, nil
}

func (s Store) save(contacts map[string]string) error {
	data, err := json.MarshalIndent(contacts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0644)
}
func (s Store) Add(name, publickey string) error {
	contacts, err := s.load()
	if err != nil {
		return err
	}
	contacts[name] = publickey
	return s.save(contacts)
}
func (s Store) Get(name string) (string, error) {
	contacts, err := s.load()
	if err != nil {
		return "", err
	}
	publickey, ok := contacts[name]
	if !ok {
		return "", os.ErrNotExist
	}
	return publickey, nil
}
