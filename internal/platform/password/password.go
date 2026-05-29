// Package password 提供基于 bcrypt 的密码加密与校验。
package password

import "golang.org/x/crypto/bcrypt"

// Encode 使用 bcrypt 加密明文密码。
func Encode(rawPassword string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Matches 校验明文密码是否与加密后的密码匹配。
func Matches(rawPassword, encodedPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(encodedPassword), []byte(rawPassword)) == nil
}
