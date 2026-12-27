package npmgraph

func appendKey(keys []string, key string) []string {
	for _, existing := range keys {
		if existing == key {
			return keys
		}
	}
	return append(keys, key)
}
func setGraphField(fields []GraphField, key string, value any) []GraphField {
	for i := range fields {
		if fields[i].Key == key {
			fields[i].Value = value
			return fields
		}
	}
	return append(fields, GraphField{Key: key, Value: value})
}
func graphOwnFields(n *Node) []GraphField {
	deps := GraphObject{}
	for _, key := range n.DependencyOrder {
		if child := n.Children[key]; child != nil {
			deps.Fields = append(deps.Fields, GraphField{key, child})
		} else if value, ok := n.Unmet[key]; ok {
			deps.Fields = append(deps.Fields, GraphField{key, value})
		}
	}
	requirements := GraphObject{}
	for _, key := range n.RequirementOrder {
		if value, ok := n.Requirements[key]; ok {
			requirements.Fields = append(requirements.Fields, GraphField{key, value})
		}
	}
	var fields []GraphField
	for _, key := range n.Manifest.FieldOrder {
		value, ok := n.Manifest.Fields[key]
		if !ok {
			continue
		}
		if ordered, exists := n.Manifest.OrderedFields[key]; exists {
			value = ordered
		}
		if key == "dependencies" {
			value = deps
		}
		fields = setGraphField(fields, key, value)
	}
	if name, ok := n.Manifest.Fields["readmeFilename"]; ok {
		fields = setGraphField(fields, "readmeFilename", name)
	}
	if description, ok := n.Manifest.Fields["description"]; ok {
		fields = setGraphField(fields, "description", description)
	}
	if !n.ArrayRoot {
		readme := any(n.Readme)
		if raw, ok := n.Manifest.Fields["readme"]; ok {
			if _, isString := raw.(string); !isString {
				readme = raw
			}
		}
		fields = setGraphField(fields, "readme", readme)
		fields = setGraphField(fields, "_id", n.ID)
	}
	if n.Invalid && n.RealName != n.Manifest.Name {
		fields = setGraphField(fields, "invalid", true)
	}
	var realName any = n.RealName
	if n.ArrayRoot && n.RealName == "" {
		realName = GraphUndefined{}
	}
	fields = setGraphField(fields, "realName", realName)
	fields = setGraphField(fields, "dependencies", deps)
	fields = setGraphField(fields, "_dependencies", requirements)
	if n.Invalid {
		fields = setGraphField(fields, "invalid", true)
	}
	fields = setGraphField(fields, "extraneous", n.Extraneous)
	fields = setGraphField(fields, "path", n.Path)
	fields = setGraphField(fields, "realPath", n.RealPath)
	var link any = GraphUndefined{}
	if n.Link != "" {
		link = n.Link
	}
	fields = setGraphField(fields, "link", link)
	if n.Parent != nil {
		fields = setGraphField(fields, "parent", n.Parent)
	}
	fields = setGraphField(fields, "depth", n.Depth)
	if _, present := n.Manifest.Fields["peerDependencies"]; !present {
		fields = setGraphField(fields, "peerDependencies", map[string]any{})
	}
	if n.Root {
		fields = setGraphField(fields, "root", true)
	}
	if n.PeerInvalid {
		fields = setGraphField(fields, "peerInvalid", true)
	}
	return fields
}
