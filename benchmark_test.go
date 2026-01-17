package json_repair

import (
	"testing"
)

// BenchmarkRepairJSON_ValidJSON 测试有效 JSON 的性能（快速路径）
func BenchmarkRepairJSON_ValidJSON(b *testing.B) {
	input := `{"name":"John","age":30,"city":"New York","email":"john@example.com"}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_InvalidJSON 测试无效 JSON 的修复性能
func BenchmarkRepairJSON_InvalidJSON(b *testing.B) {
	input := `{'name': 'John', 'age': 30, 'city': 'New York', 'email': 'john@example.com'`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_ComplexNested 测试复杂嵌套结构
func BenchmarkRepairJSON_ComplexNested(b *testing.B) {
	input := `{
		'user': {
			'name': 'John',
			'age': 30,
			'address': {
				'street': '123 Main St',
				'city': 'New York',
				'country': 'USA'
			},
			'hobbies': ['reading', 'coding', 'gaming']
		}
	}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_LargeArray 测试大数组性能
func BenchmarkRepairJSON_LargeArray(b *testing.B) {
	// 构建一个包含 100 个对象的数组
	input := "["
	for i := 0; i < 100; i++ {
		if i > 0 {
			input += ","
		}
		input += `{"id":` + string(rune('0'+i%10)) + `,"name":"item` + string(rune('0'+i%10)) + `"}`
	}
	input += "]"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkUnmarshal_ValidJSON 测试 Unmarshal 的性能
func BenchmarkUnmarshal_ValidJSON(b *testing.B) {
	input := []byte(`{"name":"John","age":30,"city":"New York"}`)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var data map[string]interface{}
		err := Unmarshal(input, &data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkUnmarshal_InvalidJSON 测试 Unmarshal 修复无效 JSON 的性能
func BenchmarkUnmarshal_InvalidJSON(b *testing.B) {
	input := []byte(`{'name': 'John', 'age': 30, 'city': 'New York'`)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var data map[string]interface{}
		err := Unmarshal(input, &data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_WithLogging 测试带日志记录的性能影响
func BenchmarkRepairJSON_WithLogging(b *testing.B) {
	input := `{'name': 'John', 'age': 30}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := RepairJSONWithLog(input, WithLogging(true))
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_StrictMode 测试严格模式的性能
func BenchmarkRepairJSON_StrictMode(b *testing.B) {
	input := `{"name":"John","age":30}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input, WithStrictMode(true))
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_MissingQuotes 测试修复缺失引号的性能
func BenchmarkRepairJSON_MissingQuotes(b *testing.B) {
	input := `{name: John, age: 30, city: New York}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRepairJSON_Comments 测试移除注释的性能
func BenchmarkRepairJSON_Comments(b *testing.B) {
	input := `{
		// User information
		"name": "John",  // First name
		"age": 30,       /* Age in years */
		"city": "New York"  # City name
	}`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := RepairJSON(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}
