package domain

import "encoding/json"

func JSONEncoder(data any) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	return jsonData, err
}
