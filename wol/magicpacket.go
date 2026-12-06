package wol

import (
	"fmt"
	"net"
	"wols/config"
	"wols/llog"
	"wols/nic"
	"wols/recent"
)

const MagicPacketLen = 102

// magicPacket is a wake-on-LAN packet: a 6-byte header followed by
// the MAC address repeated 16 times
type magicPacket struct {
	Header  [6]byte
	Payload [16]nic.HardwareAddrFixed
}

// genMagicPacket builds a magic packet from a NIC MAC address.
// mac is the NIC MAC address.
// It returns the magic packet struct.
func genMagicPacket(mac nic.HardwareAddrFixed) (packet magicPacket) {

	// Build the 6-byte header
	for idx := range packet.Header {
		packet.Header[idx] = 0xFF
	}

	// Fill the payload with 16 copies of the MAC address
	for idx := range packet.Payload {
		packet.Payload[idx] = mac
	}

	return packet
}

func BroadcastMagicPack(hwAddr nic.HardwareAddrFixed, desc string) {
	nic.ParseNif()
	for i := range nic.Nifs {
		for ii := range nic.Nifs[i].Nips {
			if nic.Nifs[i].Nips[ii].IPv != 4 {
				continue
			}

			la := net.UDPAddr{
				IP: nic.Nifs[i].Nips[ii].Ip,
			}
			ra := net.UDPAddr{
				IP:   nic.Nifs[i].Nips[ii].GetBroadcastIP(),
				Port: config.Cfg.BroadcastPort,
			}
			c, err := net.DialUDP("udp", &la, &ra)
			if err != nil {
				llog.Error(fmt.Sprint(err, ":", nic.Nifs[i].Nips[ii].Ip))
				//return err
				continue
			}

			for idx := 1; idx <= config.Cfg.BroadcastCycle; idx++ {
				_, err = c.Write(genMagicPacket(hwAddr).Bytes())
				if err != nil {
					llog.Error(err.Error())
				}
			}
			c.Close()
			llog.Info(fmt.Sprintf("from %v broadcast %v on %s:%d",
				nic.Nifs[i].Nips[ii].Ip.String(),
				hwAddr.String(),
				nic.Nifs[i].Nips[ii].GetBroadcastIP().String(),
				config.Cfg.BroadcastPort))
		}
	}

	if _, err := recent.Add(hwAddr, desc); err != nil {
		llog.Error("Add recent: " + err.Error())
	}
}

// GetMac extracts the hardware MAC address from a magic packet.
// It returns the hardware MAC address.
func (packet magicPacket) GetMac() (mac nic.HardwareAddrFixed, err error) {
	for idx := range packet.Header {
		if packet.Header[idx] != 0xFF {
			return mac, fmt.Errorf("bad MagicPacket header")
		}
	}
	for idx := range packet.Payload {
		if idx == 0 {
			mac = packet.Payload[idx]
		} else {
			if packet.Payload[idx] != mac {
				return mac, fmt.Errorf("bad MagicPacket")
			}
		}
	}
	return mac, nil
}

func (packet magicPacket) Bytes() []byte {
	buf := make([]byte, MagicPacketLen)
	for i := range buf {
		if i < 6 {
			buf[i] = 0xFF
		} else {
			buf[i] = packet.Payload[0][i%nic.HwAddrFixedLen]
		}
	}
	return buf
}

func GetMagicPacketMacFromBuffer(buf []byte) *nic.HardwareAddrFixed {
	var mac nic.HardwareAddrFixed

	if len(buf) < MagicPacketLen {
		return nil
	}

	for idx := 0; idx < len(buf)-101; idx++ {
		checkOK := false
		PayloadWrong := false
		mac_all_f := 0
		mac_all_z := 0
		// Validate the header
		for i := 0; i < 6; i++ {
			if buf[idx+i] != 0xff {
				break
			}
			if i == 5 {
				checkOK = true
			}
		}
		if !checkOK {
			continue
		}

		// Header matched: validate and extract the first of the 16 MAC copies
		for i := 0; i < nic.HwAddrFixedLen; i++ {
			mac[i] = buf[idx+i+6]
			switch buf[idx+i+6] {
			case 0xff:
				mac_all_f++
			case 0:
				mac_all_z++
			}
		}
		// Skip MAC addresses that are all 0xFF or all zero
		if mac_all_f == nic.HwAddrFixedLen || mac_all_z == nic.HwAddrFixedLen {
			continue
		}

		// Validate the MAC address
		checkOK = false
		for i := 0; i < nic.HwAddrFixedLen; i++ {
			// Compare against the remaining 15 copies
			for j := 1; j < 16; j++ {
				if buf[idx+i+6] != buf[idx+i+j*nic.HwAddrFixedLen+6] {
					PayloadWrong = true
					break
				}
			}
			// Payload validation failed; continue with the next offset
			if PayloadWrong {
				break
			}

			if i == nic.HwAddrFixedLen-1 {
				checkOK = true
			}
		}
		// Payload validation failed; continue with the next offset
		if PayloadWrong {
			continue
		}

		if checkOK {
			return &mac
		}
	}

	return nil
}

func GetMagicpacket(buf []byte) *nic.HardwareAddrFixed {
	return nil
}
