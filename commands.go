package main

import "fmt"

type command struct {
	Name string
	Args []string
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func createCommands() commands {
	cli := make(map[string]func(*state, command) error)

	return commands{
		registeredCommands: cli,
	}
}

func (c *commands) run(s *state, cmd command) error {
	commandFunc, ok := c.registeredCommands[cmd.Name]
	if !ok {
		return fmt.Errorf("command not found: %s", cmd.Name)
	}

	return commandFunc(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) error {
	c.registeredCommands[name] = f

	return nil
}
