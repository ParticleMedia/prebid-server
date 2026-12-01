package openrtb_ext

type ExtImpBidmachine struct {
	Host     string `json:"host"`
	Path     string `json:"path"`
	SellerID string `json:"seller_id"`
	TagID    string `json:"tag_id,omitempty"`
}
