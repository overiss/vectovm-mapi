package model

import "github.com/overiss/vectovm-mapi/internal/job"

// CreateDatanodeRequest defines SSH parameters for a new user datanode VM.
type CreateDatanodeRequest struct {
	UserID   string `json:"user_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name     string `json:"name" binding:"required" example:"primary-datanode"`
	Host     string `json:"host" binding:"required" example:"10.0.0.5"`
	Port     int    `json:"port" example:"22"`
	User     string `json:"user" binding:"required" example:"root"`
	Password string `json:"password" binding:"required" example:"secret"`
}

func (r *CreateDatanodeRequest) SSHPort() int {
	if r.Port == 0 {
		return 22
	}
	return r.Port
}

// DeployDatanodeVaultRequest identifies an existing datanode for Vault deployment.
type DeployDatanodeVaultRequest struct {
	UserID       string `json:"user_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	DatanodeName string `json:"datanode_name" binding:"required" example:"primary-datanode"`
}

// DatanodeRuntimeRequest identifies a datanode for live SSH inspection.
type DatanodeRuntimeRequest struct {
	UserID       string `json:"user_id" form:"user_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	DatanodeName string `json:"datanode_name" form:"datanode_name" binding:"required" example:"primary-datanode"`
}

// DatanodeRuntimeResponse contains live datanode and Vault runtime data fetched over SSH.
type DatanodeRuntimeResponse struct {
	UserID       string `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	DatanodeName string `json:"datanode_name" example:"primary-datanode"`
	Datanode     string `json:"datanode" example:"hostname\nuptime\n..."`
	VaultStatus  string `json:"vault_status" example:"● vectovm-vault.service - VectoVM Vault"`
	VaultLogs    string `json:"vault_logs" example:"Jun 24 12:00:00 host vault[123]: ..."`
}

// JobResponse is returned when a background job is accepted.
type JobResponse struct {
	JobID   string     `json:"job_id" example:"a1b2c3d4e5f6789012345678abcdef01"`
	Status  job.Status `json:"status" example:"pending"`
	Message string     `json:"message" example:"datanode provisioning accepted"`
}

// JobStatusResponse wraps the current job state.
type JobStatusResponse struct {
	Job *job.Job `json:"job"`
}

// ErrorResponse is the standard API error envelope.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}
