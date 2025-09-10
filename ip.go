package devstat

import "net"

func getNetworkInfo() []NetworkInfo {
	var netInfos []NetworkInfo
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		var netInfo NetworkInfo

		if i.Flags&net.FlagUp == 0 {
			continue // interface down
		}
		if i.Flags&net.FlagLoopback != 0 {
			continue // loopback interface
		}
		addrs, _ := i.Addrs()
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip = ip.To4()
			if ip == nil {
				continue // not an ipv4 address
			}
			netInfo.IP = ip.String()
			netInfo.Mac = i.HardwareAddr.String()
			netInfo.IfName = i.Name

			netInfos = append(netInfos, netInfo)
			break
		}
	}

	return netInfos
}
