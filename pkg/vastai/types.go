package vastai

type Offer struct {
	ID                  int     `json:"id"`
	MachineID           int     `json:"machine_id"`
	HostID              int     `json:"host_id"`
	NumGPUs             int     `json:"num_gpus"`
	GPUName             string  `json:"gpu_name"`
	GPURAM              float64 `json:"gpu_ram"`
	CPUName             string  `json:"cpu_name,omitempty"`
	CPURAM              float64 `json:"cpu_ram"`
	DiskSpace           float64 `json:"disk_space"`
	DPHTotal            float64 `json:"dph_total"`
	DLPerf              float64 `json:"dlperf"`
	Reliability         float64 `json:"reliability"`
	InetUp              float64 `json:"inet_up"`
	InetDown            float64 `json:"inet_down"`
	PCIEBW              float64 `json:"pcie_bw"`
	CUDA                float64 `json:"cuda_max_good"`
	DriverVersion       string  `json:"driver_version"`
	DirectPortCount     int     `json:"direct_port_count"`
	Geolocation         string  `json:"geolocation"`
	Duration            float64 `json:"duration"`
	Verification        string  `json:"verification"`
	Rented              bool    `json:"rented"`
	BundledResults      bool    `json:"bundled_results"`
	IsBid               bool    `json:"is_bid"`
	Webpage             string  `json:"webpage,omitempty"`
	Logo                string  `json:"logo,omitempty"`
	Computecap          int     `json:"compute_cap"`
	CreditDiscount      float64 `json:"credit_discount,omitempty"`
	CreditDiscountMax   float64 `json:"credit_discount_max,omitempty"`
	DiscountedDphTotal  float64 `json:"discounted_dph_total,omitempty"`
	DiscountedHourly    float64 `json:"discounted_hourly,omitempty"`
	DiscountedInstance  float64 `json:"discounted_instance,omitempty"`
	DphBase             float64 `json:"dph_base"`
	End                 float64 `json:"end"`
	FlopsPerDphtotal    float64 `json:"flops_per_dphtotal"`
	GpuDisplayActive    bool    `json:"gpu_display_active"`
	GpuFrac             float64 `json:"gpu_frac"`
	GpuLanes            int     `json:"gpu_lanes"`
	GpuMemBw            float64 `json:"gpu_mem_bw"`
	GpuNameID           int     `json:"gpu_name_id"`
	HasAvx              int     `json:"has_avx"`
	ImageUUID           string  `json:"image_uuid,omitempty"`
	Instance            struct {
		ID int `json:"id"`
	} `json:"instance,omitempty"`
	MinBid              float64 `json:"min_bid"`
	Mobopro             bool    `json:"mobopro"`
	NumGpus             int     `json:"num_gpus"`
	PciGen              float64 `json:"pci_gen"`
	PublicIPaddr        string  `json:"public_ipaddr"`
	Score               float64 `json:"score"`
	StartDate           float64 `json:"start_date"`
	StaticIP            bool    `json:"static_ip"`
	StorageCost         float64 `json:"storage_cost"`
	TotalFlops          float64 `json:"total_flops"`
	VcpuPerGpu          float64 `json:"vcpu_per_gpu"`
}

type OffersResponse struct {
	Offers []Offer `json:"offers"`
}

type SearchOffersOptions struct {
	Type             string  `json:"type,omitempty"` // "on-demand", "bid", "reserved"
	Limit            int     `json:"limit,omitempty"`
	AllocatedStorage float64 `json:"allocated_storage,omitempty"`
	Order            [][]string `json:"order,omitempty"`
}
