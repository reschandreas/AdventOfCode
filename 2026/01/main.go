package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	filename := "first.txt"
	find_biggest := false
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	
	defer file.Close()

	var m map[int]int = make(map[int]int)

	scanner := bufio.NewScanner(file)

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	for scanner.Scan() {
		number, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error converting number:", err)
			continue
		}
		m[number]++
	}

	type kv struct {
        Key   int
        Value int
    }

    var ss []kv
    for k, v := range m {
        ss = append(ss, kv{k, v})
    }

	
	sort.Slice(ss, func(i, j int) bool {
		if find_biggest {
			return ss[i].Value > ss[j].Value
		} else {
			return ss[i].Value < ss[j].Value
		}
	})

	sum := 1
	for i, pair := range ss {
		if i >= 3 {
			break
		}
		fmt.Println(pair.Key, pair.Value)
		sum *= pair.Key
	}
	fmt.Println("sum is", sum)
}