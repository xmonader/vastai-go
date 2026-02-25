package vastai

import (
	"fmt"
)

type Instance struct {
	ID                int     `json:"id"`
	MachineID         int     `json:"machine_id"`
	ActualStatus      string  `json:"actual_status"`
	NumGPUs           int     `json:"num_gpus"`
	GPUName           string  `json:"gpu_name"`
	GPUUtil           float64 `json:"gpu_util"`
	CPUCoresEffective float64 `json:"cpu_cores_effective"`
	CPURam            float64 `json:"cpu_ram"`
	DiskSpace         float64 `json:"disk_space"`
	SSHHost           string  `json:"ssh_host"`
	SSHPort           int     `json:"ssh_port"`
	DPHTotal          float64 `json:"dph_total"`
	ImageUUID         string  `json:"image_uuid"`
	InetUp            float64 `json:"inet_up"`
	InetDown          float64 `json:"inet_down"`
	Reliability2      float64 `json:"reliability2"`
	Label             string  `json:"label"`
	Duration          float64 `json:"duration"`
	UptimeMins        float64 `json:"uptime_mins"`
	StatusMsg         string  `json:"status_msg"`
	TargetState       string  `json:"target_state"`
}

type InstancesResponse struct {
	Instances []Instance `json:"instances"`
}

func (c *Client) ListInstances() ([]Instance, error) {
	u := "/instances/?owner=me"
	req, err := c.newRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}

	var resp InstancesResponse
	_, err = c.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Instances, nil
}

type LaunchInstanceOptions struct {
	ClientID        string            `json:"client_id"`
	Image           string            `json:"image"`
	Env             map[string]string `json:"env,omitempty"`
	Price           float64           `json:"price,omitempty"`
	Disk            float64           `json:"disk,omitempty"`
	Label           string            `json:"label,omitempty"`
	Extra           string            `json:"extra,omitempty"`
	OnStart         string            `json:"onstart,omitempty"`
	ImageLogin      string            `json:"image_login,omitempty"`
	PythonUTF8      bool              `json:"python_utf8,omitempty"`
	LangUTF8        bool              `json:"lang_utf8,omitempty"`
	UseJupyterLab   bool              `json:"use_jupyter_lab,omitempty"`
	JupyterDir      string            `json:"jupyter_dir,omitempty"`
	CreateFrom      string            `json:"create_from,omitempty"`
	Force           bool              `json:"force,omitempty"`
	CancelUnavail   bool              `json:"cancel_unavail,omitempty"`
	TemplateHashID  string            `json:"template_hash_id,omitempty"`
	User            string            `json:"user,omitempty"`
	Runtype         string            `json:"runtype,omitempty"` // "ssh", "jupyter_direc", "jupyter", "args"
	Args            []string          `json:"args,omitempty"`
}

type LaunchInstanceResponse struct {
	Success     bool   `json:"success"`
	NewContract int    `json:"new_contract"`
	Msg         string `json:"msg"`
	Error       string `json:"error"`
}

// LaunchInstance launches an instance from an offer.
// id is the offer ID.
func (c *Client) LaunchInstance(id int, opts LaunchInstanceOptions) (*LaunchInstanceResponse, error) {
	if opts.ClientID == "" {
		opts.ClientID = "me"
	}
	
	u := fmt.Sprintf("/asks/%d/", id)
	req, err := c.newRequest("PUT", u, opts)
	if err != nil {
		return nil, err
	}

	var resp LaunchInstanceResponse
	_, err = c.do(req, &resp)
	if err != nil {
		return nil, err
	}
	
	if !resp.Success {
		return &resp, fmt.Errorf("failed to launch instance: %s %s", resp.Msg, resp.Error)
	}

	return &resp, nil
}

func (c *Client) StartInstance(id int) error {
	u := fmt.Sprintf("/instances/%d/", id)
	req, err := c.newRequest("PUT", u, map[string]string{"state": "running"})
	if err != nil {
		return err
	}
	_, err = c.do(req, nil)
	return err
}

func (c *Client) StopInstance(id int) error {
	u := fmt.Sprintf("/instances/%d/", id)
	req, err := c.newRequest("PUT", u, map[string]string{"state": "stopped"})
	if err != nil {
		return err
	}
	_, err = c.do(req, nil)
	return err
}

func (c *Client) DestroyInstance(id int) error {
	u := fmt.Sprintf("/instances/%d/", id)
	req, err := c.newRequest("DELETE", u, nil)
	if err != nil {
		return err
	}
	_, err = c.do(req, nil)
	return err
}
