package database

type Database struct{}

var GlobalDatabase Database // Maybe get a better name... or not?

func Connect() error {
	return nil
}
