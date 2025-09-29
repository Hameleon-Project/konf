package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// структура для хранения состояния оболочки
type shell struct {
	cwd    string // текущий путь в VFS
	vfsDir string // путь к физическому расположению VFS
}

// parse — разбивает строку на команду и аргументы
func parse(s string) (string, []string) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return "", nil
	}
	return fields[0], fields[1:]
}

// dispatch выполнение одной команды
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

// Заглушка ls
func (sh *shell) cmdLS(args []string) error {
	fmt.Printf("ls (stub) args: %v\n", args)
	return nil
}

// Заглушка cd
func (sh *shell) cmdCD(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Команда cd ожидает ровно 1 аргумент, но получила %d", len(args))
	}
	target := simplifyPath(args[0])
	sh.cwd = target
	fmt.Printf("cd (заглушка) заменена на: %s\n", sh.cwd)
	return nil
}

// нормализация пути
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

// выполнение стартового скрипта построчно
func (sh *shell) runScript(scriptPath string) error {
	file, err := os.Open(scriptPath)
	if err != nil {
		return fmt.Errorf("cannot open script: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fmt.Printf("%s$ %s\n", sh.cwd, line) // имитация пользовательского ввода
		cmd, args := parse(line)
		if cmd == "" {
			continue
		}
		if err := sh.dispatch(cmd, args); err != nil {
			return fmt.Errorf("script line %d error: %v", lineNo, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading script: %w", err)
	}
	return nil
}

func main() {
	// Параметры командной строки
	vfsPath := flag.String("vfs", "", "Путь к физическому расположению VFS")
	scriptPath := flag.String("script", "", "Путь к стартовому скрипту")
	flag.Parse()

	// --- 2. Отладочный вывод параметров ---
	fmt.Println("=== Debug: Параметры запуска ===")
	fmt.Printf("VFS path: %s\n", *vfsPath)
	fmt.Printf("Script path: %s\n", *scriptPath)
	fmt.Println("===============================")

	sh := &shell{cwd: "/", vfsDir: *vfsPath}

	// Если передан скрипт — выполним его
	if *scriptPath != "" {
		if err := sh.runScript(*scriptPath); err != nil {
			fmt.Fprintf(os.Stderr, "script error: %v\n", err)
			os.Exit(1)
		}
	}

	// REPL
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("VFS:%s$ ", sh.cwd)
		if !scanner.Scan() {
			fmt.Println()
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		cmd, args := parse(line)
		if cmd == "" {
			continue
		}
		if err := sh.dispatch(cmd, args); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
	}
}
