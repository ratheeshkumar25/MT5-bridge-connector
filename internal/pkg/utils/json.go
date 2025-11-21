package utils

import "encoding/json"

func MustJSON(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func JSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
