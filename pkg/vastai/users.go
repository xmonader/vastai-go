package vastai

type User struct {
	ID        int     `json:"id"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Balance   float64 `json:"balance"`
	Credit    float64 `json:"credit"`
	APIKey    string  `json:"api_key"`
	SSHKey    string  `json:"ssh_key"`
	HasBilling bool    `json:"has_billing"`
}

func (c *Client) GetUser() (*User, error) {
	u := "/users/current?owner=me"
	req, err := c.newRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}

	var user User
	_, err = c.do(req, &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
