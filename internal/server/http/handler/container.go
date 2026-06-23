package hanlderHttp

type Container struct {
	Health   *HealthHandler
	Datanode *DatanodeHandler
}

func NewContainer(health *HealthHandler, datanode *DatanodeHandler) *Container {
	return &Container{
		Health:   health,
		Datanode: datanode,
	}
}
