package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/mantasbertas/web_aggregator/internal/database"
	"os"
	"time"
)

func handlerLogin(s *state, c command) error {
	if len(c.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", c.Name)
	}
	_, err := s.db.GetUser(context.Background(), c.Args[0])
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Printf("user: %s not in db so he can't login\n", c.Args[0])
		os.Exit(1)
	}

	err = s.cfg.SetUser(c.Args[0])
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("user set to:", c.Args[0])
	return nil
}

func handlerRegister(s *state, c command) error {
	if len(c.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", c.Name)
	}
	context := context.Background()
	userParams := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      c.Args[0],
	}
	user, err := s.db.CreateUser(context, userParams)
	if err != nil {
		fmt.Printf("could not register user %s\n", c.Args[0])
		os.Exit(1)
	}
	err = s.cfg.SetUser(c.Args[0])
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}
	fmt.Printf(
		`New user registered:
Name: %s,
CreatedAt: %v,
UpdatedAt: %v,
ID: %v
`,
		user.Name, user.CreatedAt, user.UpdatedAt, user.ID)

	return nil
}

func handlerUsers(s *state, c command) error {
	users, err := s.db.GetUsers(context.Background())
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Printf("user: %s not in db so he can't login\n", c.Args[0])
		os.Exit(1)
	}
	if err != nil {
		return err
	}
	for _, u := range users {
		if u == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", u)
		} else {
			fmt.Println("*", u)
		}
	}
	return nil
}

func handlerReset(s *state, c command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return fmt.Errorf("failed to reset: %s", err)
	}
	fmt.Printf("%s ran succefully\n", c.Name)
	return nil
}
