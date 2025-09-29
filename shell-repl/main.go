package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const vfsName = "VFS"

type shell struct {
	cwd string
}

func main() {
	sh := &shell{cwd: "/"} // стартовая директория в VFS
	sc := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("%s:%s$ ", vfsName, sh.cwd)

		if !sc.Scan() {
			fmt.Println()
			return
		}
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}

		cmd, args := parse(line)
		if err := sh.dispatch(cmd, args); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
	}
}

// разделение по пробелам
func parse(s string) (string, []string) {
	fields := strings.Fields(s)
	return fields[0], fields[1:]
}

func (sh *shell) dispatch(cmd string, args []string) error {
	switch cmd {
	case "exit":
		os.Exit(0)
	case "ls":
		return sh.cmdLS(args)
	case "cd":
		return sh.cmdCD(args)
	default:
		return fmt.Errorf("unknown command: %q", cmd)
	}
	return nil
}

// Заглушка ls, показывает имя команды и аргументы
func (sh *shell) cmdLS(args []string) error {
	fmt.Printf("ls (stub) args: %v\n", args)
	return nil
}

// Заглушка cd, проверяем количество аргументов
func (sh *shell) cmdCD(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Команда cd ожидает ровно 1 аргумент, но получила %d", len(args))
	}

	target := args[0]
	target = simplifyPath(target)
	sh.cwd = target
	fmt.Printf("cd (заглушка) заменена на: %s\n", sh.cwd)
	return nil
}

// нормализация пути для вида "/a/b"
func simplifyPath(p string) string {
	if p == "" {
		return "/"
	}

	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}

	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	return p
}
