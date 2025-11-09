package protocol

import "net"

type IService interface {
	/**
	认证协议
	参数:
		clientConn: 客户端连接
		serverConn: 服务器连接
	返回值:
		用户名
		密码
		状态, 0: 认证成功, 1: 认证失败
		日志信息
	*/
	Auth(clientConn, serverConn net.Conn) (string, string, int32, string)
}
