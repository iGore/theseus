package args

// OptionType describes exactly the source's CLI schema, not caller value types.
type OptionType string

const (
	BooleanType     OptionType = "Boolean"
	StringType      OptionType = "String"
	PathType        OptionType = "path"
	UnsupportedType OptionType = "{}"
)

// Option is one ordered schema row. customFormat is literal unsupported {}.
type Option struct {
	Name string
	Type OptionType
}

func schema() []Option {
	return []Option{
		{"production", BooleanType}, {"development", BooleanType}, {"json", BooleanType}, {"csv", BooleanType}, {"csvComponentPrefix", StringType}, {"markdown", BooleanType}, {"out", PathType}, {"unknown", BooleanType}, {"onlyunknown", BooleanType}, {"version", BooleanType}, {"color", BooleanType}, {"start", StringType}, {"help", BooleanType}, {"relativeLicensePath", BooleanType}, {"exclude", StringType}, {"customPath", PathType}, {"customFormat", UnsupportedType}, {"files", PathType}, {"summary", BooleanType}, {"failOn", StringType}, {"onlyAllow", StringType}, {"direct", BooleanType}, {"packages", StringType}, {"excludePackages", StringType}, {"excludePrivatePackages", BooleanType},
	}
}
func (p *Parser) Known() []Option { return schema() }
func (p *Parser) Shorts() map[string][]string {
	return map[string][]string{"v": {"--version"}, "h": {"--help"}}
}
func resolve(name string) (string, OptionType, bool) {
	var match Option
	count := 0
	for _, s := range schema() {
		if s.Name == name {
			return name, s.Type, true
		}
		if len(name) > 0 && len(name) < len(s.Name) && s.Name[:len(name)] == name {
			match = s
			count++
		}
	}
	if count == 1 {
		return match.Name, match.Type, true
	}
	return name, "", false
}
