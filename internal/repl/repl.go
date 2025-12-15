package repl

import (
	"GOD-B/internal/tree"
	"bufio"
	"cmp"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Command types
type CommandType int

const (
	CMD_INSERT CommandType = iota
	CMD_GET
	CMD_DELETE
	CMD_EXIT
	CMD_UNKNOWN
)

func REPL() {
	printBanner()

	reader := bufio.NewReader(os.Stdin)

	// 1. Select Key Type
	fmt.Println("Select Key Type (int, string):")
	fmt.Print(">> ")
	keyTypeStr, _ := reader.ReadString('\n')
	keyTypeStr = strings.TrimSpace(strings.ToLower(keyTypeStr))

	// 2. Select Value Type
	fmt.Println("Select Value Type (int, string):")
	fmt.Print(">> ")
	valTypeStr, _ := reader.ReadString('\n')
	valTypeStr = strings.TrimSpace(strings.ToLower(valTypeStr))

	fmt.Printf("Initializing B+ Tree with Key=%s, Value=%s...\n", keyTypeStr, valTypeStr)

	// Dispatch to the correct generic REPL
	switch keyTypeStr {
	case "int":
		switch valTypeStr {
		case "int":
			runGenericREPL[int, int](parseInt, parseInt)
		case "string":
			runGenericREPL[int, string](parseInt, parseString)
		default:
			fmt.Println("Unsupported value type. Defaulting to int/int")
			runGenericREPL[int, int](parseInt, parseInt)
		}
	case "string":
		switch valTypeStr {
		case "int":
			runGenericREPL[string, int](parseString, parseInt)
		case "string":
			runGenericREPL[string, string](parseString, parseString)
		default:
			fmt.Println("Unsupported value type. Defaulting to string/string")
			runGenericREPL[string, string](parseString, parseString)
		}
	default:
		fmt.Println("Unsupported key type. Defaulting to int/int")
		runGenericREPL[int, int](parseInt, parseInt)
	}
}

func runGenericREPL[K cmp.Ordered, V any](parseKey func(string) (K, error), parseVal func(string) (V, error)) {
	t := tree.NewBTree[K, V]()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("REPL Started. Commands: INSERT <k> <v>, GET <k>, DELETE <k>, EXIT")

	for {
		fmt.Print(">>> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmdStr := strings.ToUpper(parts[0])

		switch cmdStr {
		case "INSERT":
			if len(parts) < 3 {
				fmt.Println("Usage: INSERT <key> <value>")
				continue
			}
			key, err := parseKey(parts[1])
			if err != nil {
				fmt.Printf("Invalid key: %v\n", err)
				continue
			}
			val, err := parseVal(parts[2])
			if err != nil {
				fmt.Printf("Invalid value: %v\n", err)
				continue
			}
			t.Insert(key, val)
			fmt.Println("Inserted.")

		case "GET":
			if len(parts) < 2 {
				fmt.Println("Usage: GET <key>")
				continue
			}
			key, err := parseKey(parts[1])
			if err != nil {
				fmt.Printf("Invalid key: %v\n", err)
				continue
			}
			val, found := t.Get(key)
			if found {
				fmt.Printf("Value: %v\n", val)
			} else {
				fmt.Println("Key not found.")
			}

		case "DELETE":
			if len(parts) < 2 {
				fmt.Println("Usage: DELETE <key>")
				continue
			}
			key, err := parseKey(parts[1])
			if err != nil {
				fmt.Printf("Invalid key: %v\n", err)
				continue
			}
			deleted := t.Delete(key)
			if deleted {
				fmt.Println("Deleted.")
			} else {
				fmt.Println("Key not found.")
			}

		case "EXIT":
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Unknown command. Available: INSERT, GET, DELETE, EXIT")
		}
	}
}

// Helpers

func parseInt(s string) (int, error) {
	return strconv.Atoi(s)
}

func parseString(s string) (string, error) {
	return s, nil
}

func printBanner() {
	fmt.Println(`
=======================================================
 $$$$$$\   $$$$$$\  $$$$$$$\          $$$$$$$\  
$$  __$$\ $$  __$$\ $$  __$$\         $$  __$$\ 
$$ /  \__|$$ /  $$ |$$ |  $$ |        $$ |  $$ |
$$ |$$$$\ $$ |  $$ |$$ |  $$ |$$$$$$\ $$$$$$$\ |
$$ |\_$$ |$$ |  $$ |$$ |  $$ |\______|$$  __$$\ 
$$ |  $$ |$$ |  $$ |$$ |  $$ |        $$ |  $$ |
\$$$$$$  | $$$$$$  |$$$$$$$  |        $$$$$$$  |
 \______/  \______/ \_______/         \_______/ 
                                                
=======================================================`)
}
