package model

type CreateDatanodeRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port"`
	User     string `json:"user" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (r *CreateDatanodeRequest) SSHPort() int {
	if r.Port == 0 {
		return 22
	}
	return r.Port
}

type CreateDatanodeResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type DeployDatanodeVaultRequest struct {
	UserID       string `json:"user_id" binding:"required"`
	DatanodeName string `json:"datanode_name" binding:"required"`
}

type DeployDatanodeVaultResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
