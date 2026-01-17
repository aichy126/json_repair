package main

import (
	"fmt"
	"log"

	"github.com/aichy126/json_repair"
)

func main() {
	// Example 1: Missing closing brace
	input1 := `{"name": "John", "age": 30`
	result1, err := json_repair.RepairJSON(input1)
	if err != nil {
		log.Fatalf("Failed to repair JSON: %v", err)
	}
	fmt.Println("Example 1 (missing brace):")
	fmt.Println("  Input: ", input1)
	fmt.Println("  Output:", result1)
	fmt.Println()

	// Example 2: Single quotes
	input2 := `{'name': 'John', 'age': 30}`
	result2, err := json_repair.RepairJSON(input2)
	if err != nil {
		log.Fatalf("Failed to repair JSON: %v", err)
	}
	fmt.Println("Example 2 (single quotes):")
	fmt.Println("  Input: ", input2)
	fmt.Println("  Output:", result2)
	fmt.Println()

	// Example 3: Missing quotes on keys
	input3 := `{name: "John", age: 30}`
	result3, err := json_repair.RepairJSON(input3)
	if err != nil {
		log.Fatalf("Failed to repair JSON: %v", err)
	}
	fmt.Println("Example 3 (missing quotes):")
	fmt.Println("  Input: ", input3)
	fmt.Println("  Output:", result3)
	fmt.Println()

	// Example 4: With indentation
	input4 := `{"name":"John","age":30,"city":"NYC"}`
	result4, err := json_repair.RepairJSON(input4, json_repair.WithIndent(2))
	if err != nil {
		log.Fatalf("Failed to repair JSON: %v", err)
	}
	fmt.Println("Example 4 (with indentation):")
	fmt.Println("  Input: ", input4)
	fmt.Println("  Output:")
	fmt.Println(result4)
	fmt.Println()

	// Example 5: Using Unmarshal
	input5 := `{"name": "John", "age": 30`
	var data map[string]interface{}
	err = json_repair.Unmarshal([]byte(input5), &data)
	if err != nil {
		log.Fatalf("Failed to unmarshal: %v", err)
	}
	fmt.Println("Example 5 (Unmarshal):")
	fmt.Println("  Input: ", input5)
	fmt.Printf("  Data:  %+v\n", data)
}
