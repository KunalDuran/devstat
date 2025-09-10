package devstat

type ResourceStats struct {
	CPUStats    CPUInfo       `json:"cpu"`
	MemStat     MemoryInfo    `json:"memory"`
	DiskStats   []DiskInfo    `json:"disks"`
	NetStat     NetStat       `json:"network"`
	NetworkInfo []NetworkInfo `json:"network_info"`
	HostName    string        `json:"host_name"`
	Platform    string        `json:"platform"`
	BootTime    uint64        `json:"boot_time"`
}

type DiskInfo struct {
	Path       string  `json:"path"`
	MountPoint string  `json:"mount_point"`
	TotalGB    float32 `json:"total_gb"`
	UsedGB     float32 `json:"used_gb"`
}

type MemoryInfo struct {
	TotalGB  float32 `json:"total_gb"`
	UsedGB   float32 `json:"used_gb"`
	CachedGB float32 `json:"cached_gb"`
}

type NetStat struct {
	SentKB uint64 `json:"sent_kb"`
	RecvKB uint64 `json:"recv_kb"`
}

type NetworkInfo struct {
	IP     string `json:"ip"`
	IfName string `json:"ifname"`
	Mac    string `json:"4mac"`
}

type CPUInfo struct {
	TotalUsage    uint8   `json:"total_usage"`
	PhysicalCores int     `json:"physical_cores"`
	LogicalCores  int     `json:"logical_cores"`
	Model         string  `json:"model"`
	Frequency     float64 `json:"frequency"`
}
