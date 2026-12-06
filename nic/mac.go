package nic

import (
	"fmt"
	"regexp"
	"strconv"
)

const HwAddrFixedLen = 6

// MAC 网络地址 6 个字节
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

// 函数：转换文本为MAC地址
// 参数：含有MAC地址的文本
// 返回：6字节MAC地址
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
