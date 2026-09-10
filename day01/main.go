package main

import "fmt"

type ModelDeployment struct {
	Name     string
	Model    string
	GPUType  string
	GPUCount int
	Replicas int
}

var validGPU = map[string]bool{
	"H100": true,
	"H200": true,
	"A100": true,
	"L40":  true,
	"L4":   true,
}

func (m ModelDeployment) Summary() string {
	return fmt.Sprintf("Model=%s Replicas=%d GPU=%s GPUsPerReplica=%d TotalGPUs=%d", m.Model, m.GPUCount, m.GPUType, m.Replicas, m.EstimatedGPUs())
}

func (m ModelDeployment) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("deployment name cannot be empty")
	}

	if m.Replicas <= 0 {
		return fmt.Errorf("replicas must be greater than zero")
	}

	if m.GPUCount <= 0 {
		return fmt.Errorf("GPU count must be greater than zero")
	}

	if _, ok := validGPU[m.GPUType]; !ok {
		return fmt.Errorf("unsupported GPU type %s", m.GPUType)
	}

	return nil
}

func (m ModelDeployment) EstimatedGPUs() int {
	return m.GPUCount * m.Replicas
}

func main() {
	deployment := ModelDeployment{
		Name:     "llama-prod",
		Model:    "Llama-3",
		GPUType:  "H100",
		GPUCount: 2,
		Replicas: 3,
	}

	Mistraldeployment := ModelDeployment{
		Name:     "llama-prod",
		Model:    "Mistral",
		GPUType:  "L40",
		GPUCount: 1,
		Replicas: 4,
	}

	var deployments = []ModelDeployment{deployment, Mistraldeployment}

	for _, d := range deployments {
		fmt.Println(d.Summary())
	}

	if err := deployment.Validate(); err != nil {
		fmt.Println("invalid deployment:", err)
		return
	}

	if err := Mistraldeployment.Validate(); err != nil {
		fmt.Println("invalid deployment:", err)
		return
	}

	fmt.Println(deployment.Summary())
	fmt.Println(Mistraldeployment.Summary())

	fmt.Printf("%s requires %d GPUs\n",
		deployment.Name,
		deployment.EstimatedGPUs())
}
