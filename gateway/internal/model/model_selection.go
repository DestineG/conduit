package model

// ValidateModelSelection accepts the default selection and uncatalogued drivers.
func ValidateModelSelection(models []ModelDescriptor, id, effort string) error {
	if id == "" && effort == "" || len(models) == 0 {
		return nil
	}
	for _, m := range models {
		if m.ModelID != id {
			continue
		}
		if len(m.ReasoningEfforts) == 0 && effort == "" {
			return nil
		}
		for _, e := range m.ReasoningEfforts {
			if e.ID == effort {
				return nil
			}
		}
		return NewError(ErrorCodeInvalidArgument, "unsupported reasoning effort for "+id+": "+effort)
	}
	return NewError(ErrorCodeInvalidArgument, "unknown model: "+id)
}
