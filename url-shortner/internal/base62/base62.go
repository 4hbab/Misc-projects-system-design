package base62

import "strings"

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = uint64(len(alphabet))

func Encode(id uint64) string {
	if id == 0 {
		return string(alphabet[0])
	}
	var builder strings.Builder
	for id > 0 {
		builder.WriteByte(alphabet[id%base])
		id /= base
	}
	return reverse(builder.String())
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}