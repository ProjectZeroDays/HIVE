// Package teamorchestrator implements the Team Orchestrator Agent for HIVE.
// It intelligently governs and routes commands and tasks to team members
// based on their hardware resources, manages team orchestration, and coordinates
// evasive maneuvers.
package teamorchestrator

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// TeamMember represents a team member with their resources and status
type TeamMember struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`   // admin, member, operator
	Status        string    `json:"status"` // active, inactive, offline, busy
	CPU           int       `json:"cpuCores"`
	RAM           int       `json:"ramGB"`
	GPU           int       `json:"gpuMemoryGB"`
	Network       int       `json:"networkMbps"`
	CurrentTasks  int       `json:"currentTasks"`
	MaxTasks      int       `json:"maxTasks"`
	LastHeartbeat time.Time `json:"lastHeartbeat"`
	JoinedAt      time.Time `json:"joinedAt"`
	APIKey        string    `json:"apiKey"`
	StealthMode   string    `json:"stealthMode"`
	IsOnline      bool      `json:"isOnline"`
	EvasiveStatus string    `json:"evasiveStatus"` // idle, active, completed
}

// TaskAssignment represents a task assigned to a team member
type TaskAssignment struct {
	ID          string       `json:"id"`
	TaskType    string       `json:"taskType"`
	Command     string       `json:"command"`
	Payload     string       `json:"payload,omitempty"`
	AssignedTo  string       `json:"assignedTo"`
	Status      string       `json:"status"` // pending, in-progress, completed, failed
	CreatedAt   time.Time    `json:"createdAt"`
	StartedAt   *time.Time   `json:"startedAt,omitempty"`
	CompletedAt *time.Time   `json:"completedAt,omitempty"`
	Result      string       `json:"result,omitempty"`
	Error       string       `json:"error,omitempty"`
	Priority    int          `json:"priority"` // 1-5, 5 being highest
	ResourceReq TaskResource `json:"resourceReq"`
}

// TaskResource represents resource requirements for a task
type TaskResource struct {
	CPU          int `json:"cpu"`
	RAM          int `json:"ram"`
	GPU          int `json:"gpu"`
	Network      int `json:"network"`
	EstimatedMin int `json:"estimatedMin"`
}

// Orchestrator manages team orchestration
type Orchestrator struct {
	mu            sync.RWMutex
	teamMembers   map[string]*TeamMember
	tasks         map[string]*TaskAssignment
	resourcePool  *ResourcePool
	stealthConfig *StealthConfig
	logger        *log.Logger
}

// ResourcePool represents the aggregated resources from all team members
type ResourcePool struct {
	mu               sync.RWMutex
	TotalCPU         int       `json:"totalCpuCores"`
	TotalRAM         int       `json:"totalRamGB"`
	TotalGPU         int       `json:"totalGpuMemoryGB"`
	TotalNetwork     int       `json:"totalNetworkMbps"`
	AvailableCPU     int       `json:"availableCpuCores"`
	AvailableRAM     int       `json:"availableRamGB"`
	AvailableGPU     int       `json:"availableGpuMemoryGB"`
	AvailableNetwork int       `json:"availableNetworkMbps"`
	LastUpdated      time.Time `json:"lastUpdated"`
	MemberCount      int       `json:"memberCount"`
}

// StealthConfig represents the stealth configuration for the team
type StealthConfig struct {
	mu             sync.RWMutex
	Mode           string    `json:"mode"`
	BeaconInterval int       `json:"beaconInterval"`
	ProxyChains    int       `json:"proxyChains"`
	TORRouting     bool      `json:"torRouting"`
	DNSEncryption  bool      `json:"dnsEncryption"`
	DNSSEC         bool      `json:"dnssecRequired"`
	PacketFrag     bool      `json:"packetFragmentation"`
	DecoyTraffic   bool      `json:"decoyTraffic"`
	UserAgentRot   bool      `json:"userAgentRotation"`
	MACSp          bool      `json:"macSpoofing"`
	HostRot        bool      `json:"hostnameRotation"`
	DelayMin       int       `json:"timeDelayMin"`
	DelayMax       int       `json:"timeDelayMax"`
	JitterPercent  int       `json:"jitterPercent"`
	RiskTolerance  string    `json:"riskTolerance"`
	LastSynced     time.Time `json:"lastSynced"`
}

// NewOrchestrator creates a new Team Orchestrator
func NewOrchestrator() *Orchestrator {
	return &Orchestrator{
		teamMembers: make(map[string]*TeamMember),
		tasks:       make(map[string]*TaskAssignment),
		resourcePool: &ResourcePool{
			LastUpdated: time.Now(),
		},
		stealthConfig: &StealthConfig{
			Mode:           "medium",
			BeaconInterval: 600,
			ProxyChains:    2,
			TORRouting:     true,
			DNSEncryption:  true,
			DNSSEC:         true,
			PacketFrag:     true,
			DecoyTraffic:   false,
			UserAgentRot:   true,
			MACSp:          true,
			HostRot:        false,
			DelayMin:       60,
			DelayMax:       300,
			JitterPercent:  30,
			RiskTolerance:  "medium",
			LastSynced:     time.Now(),
		},
		logger: log.New(os.Stdout, "[team-orchestrator] ", log.LstdFlags),
	}
}

// RegisterTeamMember registers a new team member
func (o *Orchestrator) RegisterTeamMember(member *TeamMember) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if len(o.teamMembers) >= 4 {
		return fmt.Errorf("maximum team member limit (4) reached")
	}

	if _, exists := o.teamMembers[member.ID]; exists {
		return fmt.Errorf("team member %s already registered", member.ID)
	}

	member.JoinedAt = time.Now()
	member.LastHeartbeat = time.Now()
	member.IsOnline = true
	member.Status = "active"

	o.teamMembers[member.ID] = member
	o.updateResourcePool()
	o.logger.Printf("Team member registered: %s (%s)", member.Username, member.ID)
	return nil
}

// AssignTask assigns a task to the best available team member based on resources
func (o *Orchestrator) AssignTask(task *TaskAssignment) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if len(o.teamMembers) == 0 {
		return fmt.Errorf("no team members available")
	}

	// Find the best member based on resource requirements and current load
	bestMember := o.findBestMember(task)
	if bestMember == nil {
		return fmt.Errorf("no team member has sufficient resources for this task")
	}

	task.AssignedTo = bestMember.ID
	task.Status = "pending"
	task.CreatedAt = time.Now()
	o.tasks[task.ID] = task

	bestMember.CurrentTasks++
	o.updateResourcePool()

	o.logger.Printf("Task %s assigned to %s (%s)", task.ID, bestMember.Username, bestMember.ID)
	return nil
}

// findBestMember finds the best team member for a task based on resources
func (o *Orchestrator) findBestMember(task *TaskAssignment) *TeamMember {
	var best *TeamMember
	bestScore := -1

	for _, member := range o.teamMembers {
		if !member.IsOnline || member.Status != "active" {
			continue
		}

		// Check if member has capacity
		if member.CurrentTasks >= member.MaxTasks {
			continue
		}

		// Check resource requirements
		if member.CPU < task.ResourceReq.CPU ||
			member.RAM < task.ResourceReq.RAM ||
			member.GPU < task.ResourceReq.GPU ||
			member.Network < task.ResourceReq.Network {
			continue
		}

		// Calculate score based on available resources and current load
		availableCPU := member.CPU - (member.CurrentTasks * task.ResourceReq.CPU / member.MaxTasks)
		availableRAM := member.RAM - (member.CurrentTasks * task.ResourceReq.RAM / member.MaxTasks)
		score := availableCPU*10 + availableRAM*5 + (member.MaxTasks-member.CurrentTasks)*2

		if score > bestScore {
			bestScore = score
			best = member
		}
	}

	return best
}

// UpdateMemberResources updates a team member's resource information
func (o *Orchestrator) UpdateMemberResources(memberID string, cpu, ram, gpu, network int) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	member, ok := o.teamMembers[memberID]
	if !ok {
		return fmt.Errorf("team member %s not found", memberID)
	}

	member.CPU = cpu
	member.RAM = ram
	member.GPU = gpu
	member.Network = network
	member.LastHeartbeat = time.Now()
	member.IsOnline = true

	o.updateResourcePool()
	return nil
}

// UpdateMemberHeartbeat updates a team member's heartbeat
func (o *Orchestrator) UpdateMemberHeartbeat(memberID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	member, ok := o.teamMembers[memberID]
	if !ok {
		return fmt.Errorf("team member %s not found", memberID)
	}

	member.LastHeartbeat = time.Now()
	member.IsOnline = true
	return nil
}

// CompleteTask marks a task as completed
func (o *Orchestrator) CompleteTask(taskID, result string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	task, ok := o.tasks[taskID]
	if !ok {
		return fmt.Errorf("task %s not found", taskID)
	}

	task.Status = "completed"
	task.Result = result
	now := time.Now()
	task.CompletedAt = &now

	member, ok := o.teamMembers[task.AssignedTo]
	if ok {
		member.CurrentTasks--
		if member.CurrentTasks < 0 {
			member.CurrentTasks = 0
		}
	}

	o.updateResourcePool()
	o.logger.Printf("Task %s completed by %s", taskID, task.AssignedTo)
	return nil
}

// FailTask marks a task as failed
func (o *Orchestrator) FailTask(taskID, errorMsg string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	task, ok := o.tasks[taskID]
	if !ok {
		return fmt.Errorf("task %s not found", taskID)
	}

	task.Status = "failed"
	task.Error = errorMsg
	now := time.Now()
	task.CompletedAt = &now

	member, ok := o.teamMembers[task.AssignedTo]
	if ok {
		member.CurrentTasks--
		if member.CurrentTasks < 0 {
			member.CurrentTasks = 0
		}
	}

	o.updateResourcePool()
	o.logger.Printf("Task %s failed: %s", taskID, errorMsg)
	return nil
}

// SyncStealthSettings syncs stealth settings to all team members
func (o *Orchestrator) SyncStealthSettings(config *StealthConfig) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.stealthConfig = config
	o.stealthConfig.LastSynced = time.Now()

	for _, member := range o.teamMembers {
		member.StealthMode = config.Mode
	}

	o.logger.Printf("Stealth settings synced to %d team members", len(o.teamMembers))
	return nil
}

// TriggerEvasiveManeuver triggers evasive maneuvers for all team members
func (o *Orchestrator) TriggerEvasiveManeuver(reason string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.logger.Printf("Evasive maneuver triggered: %s", reason)

	for _, member := range o.teamMembers {
		member.EvasiveStatus = "active"
	}

	return nil
}

// GetTeamStatus returns the current status of all team members
func (o *Orchestrator) GetTeamStatus() map[string]*TeamMember {
	o.mu.RLock()
	defer o.mu.RUnlock()

	result := make(map[string]*TeamMember)
	for id, member := range o.teamMembers {
		memberCopy := *member
		result[id] = &memberCopy
	}
	return result
}

// ResourcePoolSnapshot is a copy of ResourcePool without the mutex for safe return
type ResourcePoolSnapshot struct {
	TotalCPU         int       `json:"totalCpuCores"`
	TotalRAM         int       `json:"totalRamGB"`
	TotalGPU         int       `json:"totalGpuMemoryGB"`
	TotalNetwork     int       `json:"totalNetworkMbps"`
	AvailableCPU     int       `json:"availableCpuCores"`
	AvailableRAM     int       `json:"availableRamGB"`
	AvailableGPU     int       `json:"availableGpuMemoryGB"`
	AvailableNetwork int       `json:"availableNetworkMbps"`
	LastUpdated      time.Time `json:"lastUpdated"`
	MemberCount      int       `json:"memberCount"`
}

// GetResourcePool returns the current resource pool status as a snapshot
func (o *Orchestrator) GetResourcePool() *ResourcePoolSnapshot {
	o.resourcePool.mu.RLock()
	defer o.resourcePool.mu.RUnlock()

	return &ResourcePoolSnapshot{
		TotalCPU:         o.resourcePool.TotalCPU,
		TotalRAM:         o.resourcePool.TotalRAM,
		TotalGPU:         o.resourcePool.TotalGPU,
		TotalNetwork:     o.resourcePool.TotalNetwork,
		AvailableCPU:     o.resourcePool.AvailableCPU,
		AvailableRAM:     o.resourcePool.AvailableRAM,
		AvailableGPU:     o.resourcePool.AvailableGPU,
		AvailableNetwork: o.resourcePool.AvailableNetwork,
		LastUpdated:      o.resourcePool.LastUpdated,
		MemberCount:      o.resourcePool.MemberCount,
	}
}

// updateResourcePool recalculates the resource pool from all team members
func (o *Orchestrator) updateResourcePool() {
	o.resourcePool.mu.Lock()
	defer o.resourcePool.mu.Unlock()

	totalCPU := 0
	totalRAM := 0
	totalGPU := 0
	totalNetwork := 0
	availableCPU := 0
	availableRAM := 0
	availableGPU := 0
	availableNetwork := 0
	memberCount := 0

	for _, member := range o.teamMembers {
		if member.IsOnline {
			totalCPU += member.CPU
			totalRAM += member.RAM
			totalGPU += member.GPU
			totalNetwork += member.Network
			memberCount++

			// Calculate available resources (subtract current task usage)
			taskLoad := member.CurrentTasks
			if taskLoad > member.MaxTasks {
				taskLoad = member.MaxTasks
			}
			availableCPU += member.CPU - (taskLoad * 2) // Estimate 2 CPU per task
			availableRAM += member.RAM - (taskLoad * 1) // Estimate 1 GB per task
			availableGPU += member.GPU - (taskLoad * 1)
			availableNetwork += member.Network - (taskLoad * 10)
		}
	}

	o.resourcePool.TotalCPU = totalCPU
	o.resourcePool.TotalRAM = totalRAM
	o.resourcePool.TotalGPU = totalGPU
	o.resourcePool.TotalNetwork = totalNetwork
	o.resourcePool.AvailableCPU = availableCPU
	o.resourcePool.AvailableRAM = availableRAM
	o.resourcePool.AvailableGPU = availableGPU
	o.resourcePool.AvailableNetwork = availableNetwork
	o.resourcePool.LastUpdated = time.Now()
	o.resourcePool.MemberCount = memberCount
}

// HTTP Handlers

func (o *Orchestrator) handleRegisterMember(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var member TeamMember
	if err := json.NewDecoder(r.Body).Decode(&member); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := o.RegisterTeamMember(&member); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "registered", "memberID": member.ID})
}

func (o *Orchestrator) handleAssignTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var task TaskAssignment
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := o.AssignTask(&task); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func (o *Orchestrator) handleUpdateResources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		MemberID string `json:"memberID"`
		CPU      int    `json:"cpu"`
		RAM      int    `json:"ram"`
		GPU      int    `json:"gpu"`
		Network  int    `json:"network"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := o.UpdateMemberResources(req.MemberID, req.CPU, req.RAM, req.GPU, req.Network); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func (o *Orchestrator) handleUpdateHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		MemberID string `json:"memberID"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := o.UpdateMemberHeartbeat(req.MemberID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func (o *Orchestrator) handleSyncStealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var config StealthConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := o.SyncStealthSettings(&config); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "synced", "members": fmt.Sprintf("%d", len(o.teamMembers))})
}

func (o *Orchestrator) handleTriggerEvasive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := o.TriggerEvasiveManeuver(req.Reason); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "triggered", "reason": req.Reason})
}

func (o *Orchestrator) handleGetStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := o.GetTeamStatus()
	pool := o.GetResourcePool()

	response := map[string]interface{}{
		"members":   status,
		"resources": pool,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Routes returns the HTTP routes for the orchestrator
func (o *Orchestrator) Routes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"POST /api/team/register":     o.handleRegisterMember,
		"POST /api/team/task":         o.handleAssignTask,
		"POST /api/team/resources":    o.handleUpdateResources,
		"POST /api/team/heartbeat":    o.handleUpdateHeartbeat,
		"POST /api/team/sync-stealth": o.handleSyncStealth,
		"POST /api/team/evasive":      o.handleTriggerEvasive,
		"GET /api/team/status":        o.handleGetStatus,
	}
}
