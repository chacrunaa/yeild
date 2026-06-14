package migrations

import (
	"log"
	"sync"

	"github.com/pressly/goose/v3"
)

var gooseOnce sync.Once

func InitGoose() {
	gooseOnce.Do(func() {
		if err := goose.SetDialect("postgres"); err != nil {
			log.Fatal("migrations dialect response:", err)
		}
	})
}
