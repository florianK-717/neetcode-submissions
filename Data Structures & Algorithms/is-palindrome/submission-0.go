


func isPalindrome(s string) bool {

	s = strings.ToLower(s)
	last := len(s) -1
	first := 0

	for first < last {
		if !isAlphaNumeric(s[first]) {
			first++;
			continue
		}

		if !isAlphaNumeric(s[last]) {
			last--;
			continue
		}

		if s[first] != s[last] {
			return false
		}
		first++;
		last--;
	}
	return true
}

func isAlphaNumeric(c byte) bool {
 if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
	return true
 }
 return false
}
