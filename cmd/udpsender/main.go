package main

import (
	"bufio"
	"fmt"
	"http-tcp/utils"
	"net"
	"os"
)

// UDP sender implementation
func main() {
	udpAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	utils.Check(err)

	udpConn, err := net.DialUDP("udp", nil, udpAddr)
	utils.Check(err)
	defer udpConn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println(">")

		readOut, err := reader.ReadString('\n')
		utils.Check(err)

		_, err = udpConn.Write([]byte(readOut))
		utils.Check(err)

		fmt.Printf("Message sent : %v", readOut)
	}
}
