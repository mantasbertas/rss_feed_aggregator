package main

import (
	"errors"
	"fmt"
)

type command struct {
	Name string
	Args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	fmt.Printf("running command %s\n", cmd.Name)
	f, ok := c.cmds[cmd.Name]
	if !ok {
		return errors.New("command not found")
	}
	return f(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) error {
	if _, exists := c.cmds[name]; exists {
		return fmt.Errorf("command %s already exists", name)
	}
	c.cmds[name] = f
	return nil
}
