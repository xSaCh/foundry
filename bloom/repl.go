// Redis like repl for bloom filter
package main

import (
	"bufio"
	"fmt"
	"foundry/bloom/pkg"
	"os"
	"strconv"
	"strings"
)

var GLOBAL_BLOOM map[string]pkg.BloomFilter = make(map[string]pkg.BloomFilter)

func Repl() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(":> ")
		inp, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("[Error]:", err)
		}
		// words := strings.Split(inp, " ")
		words := parseCommand(inp[:len(inp)-1])
		// fmt.Printf("words: %v %v\n", words, len(words))
		// continue
		switch words[0] {
		case "RESERVE":
			if err := handleReserve(words[1:]); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("OK")
			}
		case "ADD":
			if err := handleAdd(words[1:]); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("OK")
			}
		case "MADD":
			if err := handleMAdd(words[1:]); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("OK")
			}
		case "EXISTS":
			if exist, err := handleExists(words[1:]); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println(exist)
			}
		case "MEXISTS":
			if exists, err := handleMExists(words[1:]); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				for _, e := range exists {
					fmt.Println(e)
				}
			}
		default:
			fmt.Println("Invalid Input")
		}

	}
}

func handleReserve(words []string) error {
	if len(words) != 3 {
		return fmt.Errorf("not enough arguments")
	}
	key := words[0]
	cap, ok := strconv.Atoi(words[1])
	errorRate, ok2 := strconv.ParseFloat(words[2], 64)
	if ok != nil || ok2 != nil {
		return fmt.Errorf("invalid arguments %v %v'", ok, ok2)
	}
	bloom := pkg.NewBloomFilterFromErrorRate(uint(cap), errorRate)
	GLOBAL_BLOOM[key] = *bloom
	fmt.Printf("[DEBUG] Bits: %v\n", bloom.Capacity)
	fmt.Printf("[DEBUG] Num Hashes: %v\n", bloom.HashCount)
	return nil
}

func handleAdd(words []string) error {
	if len(words) != 2 {
		return fmt.Errorf("not enough arguments")
	}
	key := words[0]
	val := words[1]
	bloom, ok := GLOBAL_BLOOM[key]
	if !ok {
		return fmt.Errorf("key `%v` not found", key)
	}
	bloom.AddItem([]byte(val))
	return nil
}

func handleMAdd(words []string) error {
	if len(words) < 2 {
		return fmt.Errorf("not enough arguments")
	}
	key := words[0]
	for _, val := range words[1:] {
		bloom, ok := GLOBAL_BLOOM[key]
		if !ok {
			return fmt.Errorf("key `%v` not found", key)
		}
		bloom.AddItem([]byte(val))
	}
	return nil
}

func handleExists(words []string) (bool, error) {
	if len(words) != 2 {
		return false, fmt.Errorf("not enough arguments")
	}
	key := words[0]
	val := words[1]
	bloom, ok := GLOBAL_BLOOM[key]
	if !ok {
		return false, fmt.Errorf("key `%v` not found", key)
	}

	return bloom.Exists([]byte(val)), nil
}

func handleMExists(words []string) ([]bool, error) {
	if len(words) < 2 {
		return []bool{}, fmt.Errorf("not enough arguments")
	}
	key := words[0]
	exists := make([]bool, len(words)-1)
	for i, val := range words[1:] {
		bloom, ok := GLOBAL_BLOOM[key]
		if !ok {
			return []bool{}, fmt.Errorf("key `%v` not found", key)
		}
		exists[i] = bloom.Exists([]byte(val))
	}
	return exists, nil
}

func parseCommand(inp string) []string {
	inQuotes := false
	parts := []string{}
	var buf strings.Builder
	for _, s := range inp {
		if s == '"' {
			inQuotes = !inQuotes
			continue
		}
		if s == ' ' && !inQuotes {
			parts = append(parts, buf.String())
			buf.Reset()
			continue
		}
		buf.WriteRune(s)
	}
	if buf.Len() > 0 {
		parts = append(parts, buf.String())
	}
	return parts
}
