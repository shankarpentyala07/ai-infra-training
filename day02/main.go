package main

import "fmt"

type ModelDeployment struct {
	Name     string
	Model    string
	GPUType  string
	GPUCount int
	Replicas int
}

type DeploymentStore struct {
	deployments map[string]*ModelDeployment
}

var validGPU = map[string]bool{
	"H100": true,
	"H200": true,
	"A100": true,
	"L40":  true,
	"L4":   true,
}

func (s *DeploymentStore) Get(name string) (*ModelDeployment, error) {
	deployment, ok := s.deployments[name]

	if !ok {
		return nil, fmt.Errorf("%s does not exist", name)
	}

	return deployment, nil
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

func (s *DeploymentStore) Add(m *ModelDeployment) error {

	if err := m.Validate(); err != nil {
		return err
	}

	if _, ok := s.deployments[m.Name]; ok {
		return fmt.Errorf("Deployment %s already exists", m.Name)
	}

	s.deployments[m.Name] = m
	return nil
}

func NewDeploymentStore() *DeploymentStore {
	return &DeploymentStore{
		deployments: make(map[string]*ModelDeployment),
	}
}

func (m *ModelDeployment) Scale(replicas int) error {
	if replicas <= 0 {
		return fmt.Errorf("replicas must be greater than zero")
	}
	m.Replicas = replicas
	return nil
}

func main() {

	store := NewDeploymentStore()
	fmt.Println(store)

	deployment := ModelDeployment{
		Name:     "llama-prod",
		Model:    "Llama-3",
		GPUType:  "H100",
		GPUCount: 2,
		Replicas: 3,
	}

	if err := store.Add(&deployment); err != nil {
		fmt.Println("Add failed:", err)
	}

	if err := store.Add(&deployment); err != nil {
		fmt.Println("Duplicate test:", err)
	}

	found, err := store.Get("llama-prod")
	if err != nil {
		fmt.Println("Get failed:", err)
		return
	}

	_, err = store.Get("mistral-prod")
	if err != nil {
		fmt.Println("Unknown test:", err)
	}

	fmt.Println("Before:", found.Replicas)

	if err := found.Scale(6); err != nil {
		fmt.Println("Scale failed:", err)
	}

	fmt.Println("After:", found.Replicas)

	if err := deployment.Scale(0); err != nil {
		fmt.Println("Scale test:", err)
	}
}
