package cmd

type Host struct {
	Id      int    `json:"id"`
	Address string `json:"address"`
	Healthy bool
}
