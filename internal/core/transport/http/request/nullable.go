package core_http_request

import "encoding/json"

type Nullable[T any] struct {
	IsSet bool
	Value *T
}

func (n *Nullable[T]) UnmarshalJSON(data []byte) error { // стандартный JSONDecoder не знает как распарсить строку в структуру
	n.IsSet = true                        // если метод вызван, значит поле присутствовало в JSON
	return json.Unmarshal(data, &n.Value) // если пришел null, указатель - nil; если нет, то указывает на значение
	// при пустом значении в поле: IsSet = true, указатель - указывает на пустую строку (не nil)
}
