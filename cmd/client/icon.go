package main

import (
	"encoding/base64"
)

func getIcon() []byte {
	// A simple 16x16 blue icon
	const iconBase64 = "iVBORw0KGgoAAAANSUhEUgAAABAAAAAQCAYAAAAf8/9hAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAAAJcEhZcwAADsMAAA7DAcdvqGQAAAAadEVYdFNvZnR3YXJlAFBhaW50Lk5FVCB2My41LjEwMPRyoQAAAFVJREFUOE9jTKzf8p8YBrF//v5nGLqCgREqjE2MhE4D4u9//zMMXUEMg0H60DTA5oAwDIP0YWuA0wFhGAbpQ9MAmwPCMAzSh64BNgeEYRgYv+U/MQwCAED0Q22/f8+OAAAAAElFTkSuQmCC"
	
	data, _ := base64.StdEncoding.DecodeString(iconBase64)
	return data
}
