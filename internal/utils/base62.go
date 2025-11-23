package utils

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func ToBase62(num int64) string {
	if num == 0 {
		return "0"
	}

	result := ""
	for num > 0 {
		remainder := num % 62
		result = string(base62Chars[remainder]) + result
		num = num / 62
	}

	return result
}

func FromBase62(str string) int64 {
	var num int64
	for _, char := range str {
		var value int64

		if char >= '0' && char <= '9' {
			value = int64(char - '0')
		} else if char >= 'a' && char <= 'z' {
			value = int64(char-'a') + 10
		} else if char >= 'A' && char <= 'Z' {
			value = int64(char-'A') + 36
		}

		num = num*62 + value
	}

	return num
}
