package utils

import "fmt"

func GetSumStock(stockData interface{}, monStock, depot string) int {
	if stockData == nil {
		return 0
	}

	// Si monStock est "true", on ne compte que le stock du dépôt spécifié
	if monStock == "true" && depot != "" {
		if m, ok := stockData.(map[string]interface{}); ok {
			if val, ok := m[depot]; ok {
				if valFloat, ok := val.(float64); ok {
					return int(valFloat)
				}
				if valInt, ok := val.(int); ok {
					return valInt
				}
				if valStr, ok := val.(string); ok {
					var i int
					fmt.Sscanf(valStr, "%d", &i)
					return i
				}
			}
		}
		return 0
	}

	// Sinon, on compte tout le stock
	total := 0
	if m, ok := stockData.(map[string]interface{}); ok {
		for _, v := range m {
			if valFloat, ok := v.(float64); ok {
				total += int(valFloat)
			} else if valInt, ok := v.(int); ok {
				total += valInt
			} else if valStr, ok := v.(string); ok {
				var i int
				fmt.Sscanf(valStr, "%d", &i)
				total += i
			}
		}
	}
	return total
}
