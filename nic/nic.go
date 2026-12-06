package nic

import (
	"net"
)

type Nip struct {
	IPv   int       `json:"-"`
	Ip    net.IP    `json:"ip"`
	IpNet net.IPNet `json:"-"`
}

type Nif struct {
	Index  int              `json:"index"`
	Name   string           `json:"name"`
	Mac    net.HardwareAddr `json:"-"`
	MacStr string           `json:"mac"`
	Nips   []Nip            `json:"nips,omitempty"`
}

var Nifs []Nif

func (n *Nip) GetBroadcastIP() net.IP {
	if len(n.Ip) != 4 { //len(n.IpNet.Mask)
		return nil
	}

	broadcast := net.IP(make([]byte, len(n.Ip)))

	for idx := range n.Ip {
		broadcast[idx] = n.Ip[idx] | ^n.IpNet.Mask[idx]
	}
	return broadcast
}

func (n *Nip) IsBroadcastIP(ip net.IP) bool {
	if len(ip) != 4 {
		ip = ip.To4()
	}
	if ip == nil {
		return false
	}

	ipCast := n.GetBroadcastIP()
	if ipCast == nil {
		return false
	}

	for i := range ipCast {
		if ipCast[i] != ip[i] {
			return false
		}
	}
	return true
}

func ParseNif() error {
	Nifs = Nifs[0:0]

	ns, err := net.Interfaces()
	if err != nil {
		return err
	}

	for i := range ns {
		var n Nif
		var nips []Nip

		if ns[i].Flags&net.FlagRunning != net.FlagRunning {
			continue
		}

		if ns[i].Flags&net.FlagLoopback == net.FlagLoopback {
			continue
		}

		n.Index = ns[i].Index
		n.Name = ns[i].Name
		n.Mac = ns[i].HardwareAddr
		n.MacStr = n.Mac.String()

		addrs, _ := ns[i].Addrs()
		for j := range addrs {
			var nip Nip

			ip, ipnet, _ := net.ParseCIDR(addrs[j].String())

			ip4 := ip.To4()
			if ip4 == nil {
				continue
			}
			nip.Ip = ip4

			nip.IPv = len(nip.Ip)
			nip.IpNet = *ipnet

			if nip.Ip.IsLoopback() || nip.Ip.IsUnspecified() {
				break
			}
			nips = append(nips, nip)
		}
		n.Nips = nips
		Nifs = append(Nifs, n)
	}

	return nil
}
