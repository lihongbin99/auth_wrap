package rdp

import (
	"fmt"
	"net"

	"github.com/lihongbin99/auth_wrap/pkg/protocol"
)

type RdpService struct {
}

func NewService() protocol.IService {
	return &RdpService{}
}

func (r *RdpService) Auth(clientConn, serverConn net.Conn) (string, string, int32, string) {
	buf := make([]byte, 64*1024)
	var err error

	lengths := []int{0, 0, 0, 0, 0, 0, 0, 0}

	// Connection Request
	lengths[0], err = transferData(clientConn, serverConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// Connection Confirm
	lengths[1], err = transferData(serverConn, clientConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// ClientHello
	lengths[2], err = transferData(clientConn, serverConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// ServerHello
	lengths[3], err = transferData(serverConn, clientConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// TODO
	lengths[4], err = transferData(clientConn, serverConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// TODO
	lengths[5], err = transferData(serverConn, clientConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// TODO
	lengths[6], err = transferData(clientConn, serverConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// TODO
	lengths[7], err = transferData(serverConn, clientConn, buf)
	if err != nil {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	// success: 81, failed: 37
	if lengths[7] != 81 {
		return "", "", 1, fmt.Sprintf("%v", err)
	}

	return "", "", 0, fmt.Sprintf("%v", err)
}

func transferData(connFrom, connTo net.Conn, buf []byte) (int, error) {
	n, err := connFrom.Read(buf)
	if err != nil {
		return 0, err
	}
	connTo.Write(buf[:n])
	return n, nil
}
