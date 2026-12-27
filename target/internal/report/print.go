package report

import "strconv"

func Print(value any, log func(string)) error {
	if arr, ok := value.([]any); ok {
		obj := &TreeObject{}
		for i, v := range arr {
			obj.Properties = append(obj.Properties, TreeProperty{strconv.Itoa(i), v})
		}
		value = obj
	}
	s, err := Tree(value)
	if err != nil {
		return err
	}
	log(s)
	return nil
}
