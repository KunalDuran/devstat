package devstat

import (
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/shirou/gopsutil/host"
)

func Stats() (*ResourceStats, error) {
	resourceStats := &ResourceStats{}
	a, e := cpuUsage()
	if e != nil {
		return nil, e
	}
	resourceStats.CPUStats = *a
	b, e := memoryStats()
	if e != nil {
		return nil, e
	}
	resourceStats.MemStat = *b
	c, e := diskStats()
	if e != nil {
		return nil, e
	}
	resourceStats.DiskStats = c
	d, e := netStats()
	if e != nil {
		return nil, e
	}
	resourceStats.NetStat = *d

	resourceStats.NetworkInfo = getNetworkInfo()

	bootTime, _ := host.BootTime()
	resourceStats.BootTime = bootTime
	hostname, _ := os.Hostname()

	platform, _, _, _ := host.PlatformInformation()
	resourceStats.Platform = platform
	resourceStats.HostName = hostname

	return resourceStats, nil
}

func WebRequest(method, url, postdata string) ([]byte, int, error) {

	req, err := http.NewRequest(method, url, strings.NewReader(postdata))
	if err != nil {
		return nil, 500, err
	}

	headers := map[string]string{}
	for key, value := range headers {
		req.Header.Add(key, value)
	}

	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	statusCode := resp.StatusCode

	// read body
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, statusCode, err
	}
	return body, statusCode, nil
}
