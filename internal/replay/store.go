package replay

type SessionStore interface {
	Save(session []byte, filename string) error
	Load(filename string) ([]byte, error)
}
