package nic

import (
	"fmt"
	"regexp"
	"strconv"
)

const HwAddrFixedLen = 6

// HardwareAddrFixed is a 6-byte MAC network address
type HardwareAddrFixed [6]byte

func (mac HardwareAddrFixed) String() string {
	const macDigit = "0123456789ABCDEF"
	//const macDigit = "0123456789abcdef"

	buf := make([]byte, 0, HwAddrFixedLen*3-1)
	for i, b := range mac {
		if i > 0 {
			buf = append(buf, ':')
		}
		buf = append(buf, macDigit[b>>4])
		buf = append(buf, macDigit[b&0xF])
	}
	return string(buf)
}

// StringToMAC converts a text representation into a MAC address.
// strMAC is the text containing the MAC address.
// It returns the 6-byte MAC address.
func StringToMAC(strMAC string) (mac HardwareAddrFixed, err error) {
	var reMAC *regexp.Regexp
	var ui int
	switch len(strMAC) {
	case 12:
		reMAC = regexp.MustCompile(`^[0-9a-fA-F]+$`)
		ui = 2
	case 17:
		reMAC = regexp.MustCompile(`^([0-9a-fA-F]{2}[:-]){5}([0-9a-fA-F]{2})$`)
		ui = 3
	default:
		return HardwareAddrFixed{}, fmt.Errorf("not IEEE 802 MAC-48 address, wrong length")
	}

	if !reMAC.MatchString(strMAC) {
		return HardwareAddrFixed{}, fmt.Errorf("%s not IEEE 802 MAC-48 address", strMAC)
	}

	for i := 0; i < 6; i++ {
		res, _ := strconv.ParseInt(strMAC[i*ui:i*ui+2], 16, 16)
		mac[i] = byte(res)
	}

	return mac, nil
}
