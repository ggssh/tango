package regexpmodels

import "regexp"

func Version(s string) string {
	re, err := regexp.Compile(`^v(\d+)\.(\d+)$`)
	if err != nil {
		return ""
	}
	m := re.FindStringSubmatch(s)
	if len(m) != 3 {
		return ""
	}
	return m[1] + re.ReplaceAllString(s, "$2")
}

func Is(p, s string) bool {
	ok, err := regexp.MatchString(p, s)
	return ok && err == nil
}
