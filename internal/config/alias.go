package config

func IsValidAliasName(name string) bool {
	if name == "" {
		return false
	}

	for i, r := range name {
		if i == 0 {
			if !isAliasNameStart(r) {
				return false
			}
			continue
		}
		if !isAliasNamePart(r) {
			return false
		}
	}
	return true
}

func isAliasNameStart(r rune) bool {
	return r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}

func isAliasNamePart(r rune) bool {
	return isAliasNameStart(r) || (r >= '0' && r <= '9')
}
