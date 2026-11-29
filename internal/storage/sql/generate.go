//go:build ignore

// Command generate runs the GORM Gen generator for the sql storage adapter.
//
// It opens a temporary SQLite database, applies the migrations and
// generates the repository in gen.go. Run it with: go run generate.go
package main

import (
	"fmt"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gen"
	"gorm.io/gorm"

	"github.com/kirillshkro/gophkeeper/internal/storage/sql/model"
)

//go:run generate.go
func main() {
	db, err := gorm.Open(sqlite.Open("file:test.db?mode=memory"), &gorm.Config{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := db.AutoMigrate(&model.Item{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	g := gen.NewGenerator(gen.Config{
		OutPath: "internal/storage/sql",
		OutFile: "gen.go",
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	g.UseDB(db)
	g.ApplyBasic(model.Item{})
	g.Execute()
}
