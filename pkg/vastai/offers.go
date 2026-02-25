package vastai

// SearchOffers searches for available instances.
// query can be a map[string]interface{} representing the search filters and options.
// Example:
//
//	query := map[string]interface{}{
//	    "type": "on-demand",
//	    "limit": 10,
//	    "gpu_name": map[string]interface{}{"eq": "RTX 3090"},
//	}
func (c *Client) SearchOffers(query interface{}) ([]Offer, error) {
	req, err := c.newRequest("POST", "/bundles/", query)
	if err != nil {
		return nil, err
	}

	var resp OffersResponse
	_, err = c.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Offers, nil
}
