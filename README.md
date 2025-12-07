Ошибка в connection.go
Перепутаны высота и ширина:
```go
func getSize(buf []byte) *size {
	return &size{
		Width:  uint16(binary.BigEndian.Uint32(buf)),
		Height: uint16(binary.BigEndian.Uint32(buf[4:])),
	}
}```