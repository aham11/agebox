package contacts

import (
	"encoding/json"
	"os"
)

type Store struct {
	Path string
}

func (s Store) load() (map[string]string, error) {
	file, err := os.Open(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	defer file.Close()
	var contacts map[string]string
	if err := json.NewDecoder(file).Decode(&contacts); err != nil {
		return nil, err
	}
	return contacts, nil
}

func (s Store) save(contacts map[string]string) error {
	file, err := os.Create(s.Path)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")
	return encoder.Encode(contacts)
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
