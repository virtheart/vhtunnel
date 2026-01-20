package msg

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// ReadMsg 从 io.Reader 读取消息
func ReadMsg(r io.Reader) (Message, error) {
	// 1. 读取类型 (1 byte)
	var typeBuf [1]byte
	if _, err := io.ReadFull(r, typeBuf[:]); err != nil {
		return nil, err
	}
	typeByte := typeBuf[0]

	// 2. 获取消息对象实例
	msgObj, ok := msgTypeMap[typeByte]
	if !ok {
		return nil, fmt.Errorf("unknown message type: %c", typeByte)
	}

	// 3. 读取长度 (8 bytes)
	var lenBuf [8]byte
	if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint64(lenBuf[:])

	// 限制最大消息长度，防止内存溢出 (例如 10MB)
	if length > 10*1024*1024 {
		return nil, fmt.Errorf("message too large: %d", length)
	}

	// 4. 读取 Body
	bodyBuf := make([]byte, length)
	if _, err := io.ReadFull(r, bodyBuf); err != nil {
		return nil, err
	}

	// 5. 反序列化
	// msgObj 是值类型 (e.g. Login{})
	// reflect.New 创建指向该类型的指针 (e.g. *Login)
	newMsg := reflect.New(reflect.TypeOf(msgObj)).Interface()
	if err := json.Unmarshal(bodyBuf, newMsg); err != nil {
		return nil, err
	}

	return newMsg, nil
}

// WriteMsg 向 io.Writer 写入消息
func WriteMsg(w io.Writer, msg Message) error {
	// 1. 确定类型
	var typeByte byte
	found := false

	// 获取消息的实际类型（去除指针）
	v := reflect.ValueOf(msg)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	msgType := v.Type()

	for t, m := range msgTypeMap {
		if reflect.TypeOf(m) == msgType {
			typeByte = t
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("unknown message type: %v", msgType)
	}

	// 2. 序列化 Body
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// 3. 写入
	// Type (1 byte)
	if _, err := w.Write([]byte{typeByte}); err != nil {
		return err
	}

	// Length (8 bytes)
	var lenBuf [8]byte
	binary.BigEndian.PutUint64(lenBuf[:], uint64(len(body)))
	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}

	// Body
	if _, err := w.Write(body); err != nil {
		return err
	}

	return nil
}
