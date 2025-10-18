package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/mantasbertas/web_aggregator/internal/config"
	"github.com/mantasbertas/web_aggregator/internal/database"
)

type state struct {
	cfg config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Print(err)
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		fmt.Printf("Could not open the database: %s", err)
		os.Exit(1)
	}
	dbQueries := database.New(db)

	st := state{
		cfg: cfg,
		db:  dbQueries,
	}

	commands := commands{
		cmds: make(map[string]func(*state, command) error),
	}
	err = commands.register("login", handlerLogin)
	if err != nil {
		fmt.Print(err)
	}
	err = commands.register("register", handlerRegister)
	if err != nil {
		fmt.Print(err)
	}
	err = commands.register("reset", handlerReset)
	if err != nil {
		fmt.Print(err)
	}
	err = commands.register("users", handlerUsers)
	if err != nil {
		fmt.Print(err)
	}

	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough argument provided")
		os.Exit(1)
	}
	cmd_name := args[1]
	cmd_args := args[2:]
	passed_cmd := command{Name: cmd_name, Args: cmd_args}

	err = commands.run(&st, passed_cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)

	}

}
