package rdp

import (
	"encoding/binary"
	"fmt"
)

type Negotiate struct {
	TPKT                  TPKTHeader
	ISO                   ISOTransportProtocol
	RemoteDesktopProtocol RemoteDesktopProtocol
}

type TPKTHeader struct {
	Version  uint8  // TPKT协议版本，固定为3
	Reserved uint8  // 保留字段，固定为0
	Length   uint16 // 整个TPKT包的长度
}

type ISOTransportProtocol struct {
	Length uint8 // 后面X.224 TPDU部分长度
	/*
		PDUType字段用于指示PDU的类型：
		0xE0: PDU_TYPE_CONNECTION_REQUEST（表示 "Connection Request"）
		0xD0: PDU_TYPE_CONNECTION_CONFIRM（表示 "Connection Confirm"）
	*/
	PDUType     uint8
	Destination uint16 // 首次建立连接时客户端填0, 服务端也返回0
	Source      uint16 // 首次建立连接时客户端填0, 服务端返回引用号
	Flags       uint8  // Class 0 无恢复/重传特性
	Cookie      string
}

type RemoteDesktopProtocol struct {
	/*
		Type字段用于指示请求的类型：
		0x01: RDP_NEG_REQ（表示协商请求）
		0x02: RDP_NEG_RSP（表示协商响应）
	*/
	Type   uint8
	Flags  uint8
	Length uint16
	/*
		RequestedProtocols字段是一个32位整数，用于指定客户端支持的协议列表。
		每个位代表一个协议，从最低位开始：
		0x01: PROTOCOL_RDP 传统 RDP 加密
		0x02: PROTOCOL_SSL TLS 安全层 (SSL)
		0x08: PROTOCOL_HYBRID CredSSP (NLA)
	*/
	Protocols uint32
}

func (r *Negotiate) Unmarshal(data []byte) error {
	if len(data) < 19 {
		return fmt.Errorf("data too short, need 19 bytes, actual %d bytes", len(data))
	}

	offset := 0

	// 解析 TPKT
	r.TPKT.Version = data[offset]
	offset++
	r.TPKT.Reserved = data[offset]
	offset++
	r.TPKT.Length = binary.BigEndian.Uint16(data[offset:])
	offset += 2

	// 解析 ISO
	r.ISO.Length = data[offset]
	offset++
	r.ISO.PDUType = data[offset]
	offset++
	r.ISO.Destination = binary.BigEndian.Uint16(data[offset:])
	offset += 2
	r.ISO.Source = binary.BigEndian.Uint16(data[offset:])
	offset += 2
	r.ISO.Flags = data[offset]
	offset++

	// 检查是否有cookie（以'C'开头，即0x43）
	if offset < len(data) && data[offset] == 0x43 {
		// 检查是否有足够的字节来包含"Cookie: "（8个字节）
		if offset+8 > len(data) {
			return fmt.Errorf("data too short for cookie header")
		}

		// 跳过"Cookie: "（43 6f 6f 6b 69 65 3a 20）
		cookieHeader := string(data[offset : offset+8])
		if cookieHeader != "Cookie: " {
			return fmt.Errorf("invalid cookie header: %s", cookieHeader)
		}
		offset += 8

		// 查找cookie的结尾（\r\n，即0x0d 0x0a）
		cookieStart := offset
		cookieEnd := -1
		for i := offset; i < len(data)-1; i++ {
			if data[i] == 0x0d && data[i+1] == 0x0a {
				cookieEnd = i
				break
			}
		}

		if cookieEnd == -1 {
			return fmt.Errorf("cookie not terminated with \\r\\n")
		}

		// 提取cookie值
		r.ISO.Cookie = string(data[cookieStart:cookieEnd])
		offset = cookieEnd + 2 // 跳过\r\n
	}

	// 解析 RemoteDesktopProtocolRequest
	r.RemoteDesktopProtocol.Type = data[offset]
	offset++
	r.RemoteDesktopProtocol.Flags = data[offset]
	offset++
	r.RemoteDesktopProtocol.Length = binary.LittleEndian.Uint16(data[offset:])
	offset += 2
	r.RemoteDesktopProtocol.Protocols = binary.LittleEndian.Uint32(data[offset:])
	offset += 4

	return nil
}
