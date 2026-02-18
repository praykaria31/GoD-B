package repl

import (
	"GOD-B/internal/tree"
	"GOD-B/internal/wal"
	"bufio"
	"cmp"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// command types   ====> to classify user query input type.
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
	dbName, isNew := selectDatabase(reader)

	// initialize write ahead logger
	w, err := wal.NewWAL("log", dbName)
	if err != nil {
		fmt.Printf("failed to initialize WAL: %v\n", err)
		return
	}
	defer w.Close()

	var keyTypeStr, valTypeStr string
	var logs []string

	if isNew {
		// 1. Select Key Type
		fmt.Println("select Key Type (int, string):")
		fmt.Print(">> ")
		keyTypeStr, _ = reader.ReadString('\n')
		keyTypeStr = strings.TrimSpace(strings.ToLower(keyTypeStr))

		// 2. Select Value Type
		fmt.Println("select Value Type (int, string):")
		fmt.Print(">> ")
		valTypeStr, _ = reader.ReadString('\n')
		valTypeStr = strings.TrimSpace(strings.ToLower(valTypeStr))

		// wite Meta to WAL
		w.Write(fmt.Sprintf("META %s %s", keyTypeStr, valTypeStr)) // meta in wal identifies the key and value type during wal replay
	} else {
		// read existing logs for recovery
		var err error
		logs, err = w.ReadLogs()
		if err != nil {
			fmt.Printf("failed to read logs: %v\n", err)
			return
		}

		// try find META header
		foundMeta := false
		for _, line := range logs {
			if strings.HasPrefix(line, "META ") {
				parts := strings.Fields(line)
				if len(parts) >= 3 {
					keyTypeStr = parts[1]
					valTypeStr = parts[2]
					foundMeta = true
					break
				}
			}
		}

		if foundMeta {
			fmt.Println("The key : ", keyTypeStr," value : ", valTypeStr)
		} else {
			// fallback for legacy databases without META
			fmt.Println("select Key Type (int, string):")
			fmt.Print(">> ")
			keyTypeStr, _ = reader.ReadString('\n')
			keyTypeStr = strings.TrimSpace(strings.ToLower(keyTypeStr))

			fmt.Println("select Value Type (int, string):")
			fmt.Print(">> ")
			valTypeStr, _ = reader.ReadString('\n')
			valTypeStr = strings.TrimSpace(strings.ToLower(valTypeStr))
		}

		if len(logs) > 0 {
			count := 0
			// count actual data entries (excluding META)
			for _, line := range logs {
				if !strings.HasPrefix(line, "META ") {
					count++
				}
			}
			if count > 0 {
				fmt.Printf("replaying %d entries from WAL...\n", count)
			}
		}
	}

	fmt.Println("Initializing B+ Tree with Key = ",keyTypeStr,", Value = ", valTypeStr);

	// dispatch to the correct generic REPL
	switch keyTypeStr {
	case "int":
		switch valTypeStr {
		case "int":
			runGenericREPL[int, int](w, logs, parseInt, parseInt)
		case "string":
			runGenericREPL[int, string](w, logs, parseInt, parseString)
		default:
			fmt.Println("unsupported value type, defaulting to int/int")
			runGenericREPL[int, int](w, logs, parseInt, parseInt)
		}
	case "string":
		switch valTypeStr {
		case "int":
			runGenericREPL[string, int](w, logs, parseString, parseInt)
		case "string":
			runGenericREPL[string, string](w, logs, parseString, parseString)
		default:
			fmt.Println("unsupported value type defaulting to string/string")
			runGenericREPL[string, string](w, logs, parseString, parseString)
		}
	default:
		fmt.Println("unsupported key type defaulting to int/int")
		runGenericREPL[int, int](w, logs, parseInt, parseInt)
	}
}

// a generic read-eval-print-loop ===> REPl loop
func runGenericREPL[K cmp.Ordered, V any](w *wal.WALManager, logs []string, parseKey func(string) (K, error), parseVal func(string) (V, error)) {
	t := tree.NewBTree[K, V]()

	// RECOVERY: replay logs
	for _, line := range logs {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		// ignore META line
		if parts[0] == "META" {
			continue
		}

		cmdStr := strings.ToUpper(parts[0])

		switch cmdStr {
		case "INSERT":
			if len(parts) >= 3 {
				key, err1 := parseKey(parts[1])
				val, err2 := parseVal(parts[2])
				if err1 == nil && err2 == nil {
					t.Insert(key, val)
				}
			}
		case "DELETE":
			if len(parts) >= 2 {
				key, err := parseKey(parts[1])
				if err == nil {
					t.Delete(key)
				}
			}
		}
	}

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
				fmt.Println("use :  INSERT <key> <value>")
				continue
			}
			key, err := parseKey(parts[1])
			if err != nil {
				fmt.Printf("Invalid key: %v\n", err)
				continue
			}
			val, err := parseVal(parts[2])
			if err != nil {
				fmt.Printf("invalid value: %v\n", err)
				continue
			}
			t.Insert(key, val)
			// log to WAL which will log it 
			w.Write(fmt.Sprintf("INSERT %v %v", key, val))
			fmt.Println("Inserted.")

		case "GET":
			if len(parts) < 2 {
				fmt.Println("use :  GET <key>")
				continue
			}
			key, err := parseKey(parts[1])
			if err != nil {
				fmt.Printf("invalid key: %v\n", err)
				continue
			}
			val, found := t.Get(key)
			if found {
				fmt.Printf("%v\n", val)
			} else {
				fmt.Println("key not found")
			}

		case "DELETE":
			if len(parts) < 2 {
				fmt.Println("use : DELETE <key>")
				continue
			}
			key, err := parseKey(parts[1])
			if err != nil {
				fmt.Printf("invalid key : %v\n", err)
				continue
			}
			deleted := t.Delete(key)
			if deleted {
				// Log to WAL
				w.Write(fmt.Sprintf("DELETE %v", key))
				fmt.Println("deleted")
			} else {
				fmt.Println("key not found")
			}

		case "EXIT":
			fmt.Println("existing...")
			return

		default:
			fmt.Println("unknown command")
		}
	}
}

// extra helpers

func parseInt(s string) (int, error) {
	return strconv.Atoi(s)
}

func parseString(s string) (string, error) {
	return s, nil
}

func printBanner() {
	fmt.Println(`

 $$$$$$\   $$$$$$\  $$$$$$$\          $$$$$$$\  
$$  __$$\ $$  __$$\ $$  __$$\         $$  __$$\ 
$$ /  \__|$$ /  $$ |$$ |  $$ |        $$ |  $$ |
$$ |$$$$\ $$ |  $$ |$$ |  $$ |$$$$$$\ $$$$$$$\ |
$$ |\_$$ |$$ |  $$ |$$ |  $$ |\______|$$  __$$\ 
$$ |  $$ |$$ |  $$ |$$ |  $$ |        $$ |  $$ |
\$$$$$$  | $$$$$$  |$$$$$$$  |        $$$$$$$  |
 \______/  \______/ \_______/         \_______/ 
 

 `)
}

func selectDatabase(reader *bufio.Reader) (string, bool) {
	fmt.Println("\n\n\n")
	fmt.Println(" MODE ")
	fmt.Println("\n\n\n")
	fmt.Println("1 existing DB")
	fmt.Println("2 create new DB")
	fmt.Print("select option: ")

	for {
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "1" {
			// existing DB flow
			return selectExistingDatabase(reader)
		} else if input == "2" {
			// new DB flow
			return selectNewDatabase(reader)
		}
		fmt.Print("invalid option enter 1 or 2 : ")
	}
}

func selectExistingDatabase(reader *bufio.Reader) (string, bool) {
	fmt.Println("\n--- existing DB ---")
	files, err := os.ReadDir("log")
	var dbs []string
	if err == nil {
		for _, f := range files {
			if !f.IsDir() && strings.HasSuffix(f.Name(), ".log") {
				dbs = append(dbs, strings.TrimSuffix(f.Name(), ".log"))
			}
		}
	}

	if len(dbs) == 0 {
		fmt.Println("no existing databases found")
		fmt.Println("redirecting to create new database")
		return selectNewDatabase(reader)
	}

	for i, db := range dbs {
		fmt.Printf("%d. %s\n", i+1, db)
	}

	fmt.Print("enter db number: ")
	for {
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		// check if user entered a number
		if idx, err := strconv.Atoi(input); err == nil {
			if idx >= 1 && idx <= len(dbs) {
				return dbs[idx-1], false
			}
		}

		// check if user entered a name (case-insensitive match)
		for _, db := range dbs {
			if strings.EqualFold(db, input) {
				return db, false
			}
		}

		fmt.Print("DB not found try again : ")
	}
}

func selectNewDatabase(reader *bufio.Reader) (string, bool) {
	fmt.Print("\nenter new DB name: ")
	for {
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)
		if name == "" {
			fmt.Print("DB name cannot be empty")
			continue
		}

		// check if already exists
		if _, err := os.Stat(fmt.Sprintf("log/%s.log", name)); err == nil {
			fmt.Print("DB already exists try another name : ")
			continue
		}

		return name, true
	}
}
