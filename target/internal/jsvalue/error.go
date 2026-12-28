package jsvalue

func NewError(message string) Value {
	o := NewObject()
	o.prototype = NewObject()
	o.prototype.SetHidden("name", String("Error"))
	o.SetHidden("message", String(message))
	o.SetHidden("stack", String(""))
	return Value{Kind: ErrorKind, Object: o}
}
func NewSyntaxError(message string) Value {
	v := NewError(message)
	v.Object.prototype.SetHidden("name", String("SyntaxError"))
	return v
}
