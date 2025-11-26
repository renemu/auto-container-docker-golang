package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

// RegisterRequest adalah struktur untuk request registrasi
type RegisterRequest struct {
	Phone        string `json:"phone"`
	NameSubdomain string `json:"name_subdomain"`
}

// RegisterResponse adalah struktur untuk response registrasi
type RegisterResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	ContainerID   string `json:"container_id,omitempty"`
	Port          int    `json:"port,omitempty"`
	NameSubdomain string `json:"name_subdomain,omitempty"`
}

// UpdateRequest adalah struktur untuk request update container
type UpdateRequest struct {
	NameSubdomain string `json:"name_subdomain"` // Container name yang akan diupdate
	Phone         string `json:"phone,omitempty"` // Phone baru (optional)
	NewSubdomain  string `json:"new_subdomain,omitempty"` // Subdomain baru (optional, untuk rename)
}

// UpdateResponse adalah struktur untuk response update
type UpdateResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	ContainerID   string `json:"container_id,omitempty"`
	Port          int    `json:"port,omitempty"`
	NameSubdomain string `json:"name_subdomain,omitempty"`
	Phone         string `json:"phone,omitempty"`
}

// ContainerInfo adalah struktur informasi container
type ContainerInfo struct {
	ContainerID   string `json:"container_id"`
	NameSubdomain string `json:"name_subdomain"`
	Phone         string `json:"phone"`
	Port          int    `json:"port"`
	Status        string `json:"status"`
}

// DeleteRequest adalah struktur untuk request delete container
type DeleteRequest struct {
	NameSubdomain string `json:"name_subdomain"` // Container name yang akan dihapus
}

// DeleteResponse adalah struktur untuk response delete
type DeleteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ListResponse adalah struktur untuk response list containers
type ListResponse struct {
	Success   bool            `json:"success"`
	Message   string          `json:"message"`
	Containers []ContainerInfo `json:"containers,omitempty"`
	Count     int             `json:"count,omitempty"`
}

func main() {
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/update", updateHandler)
	http.HandleFunc("/list", listHandler)
	http.HandleFunc("/delete", deleteHandler)
	
	port := ":8080"
	log.Printf("Server berjalan di port %s", port)
	log.Printf("Endpoint: POST http://localhost%s/register", port)
	log.Printf("Endpoint: PUT http://localhost%s/update", port)
	log.Printf("Endpoint: GET http://localhost%s/list", port)
	log.Printf("Endpoint: DELETE http://localhost%s/delete", port)
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Gagal menjalankan server:", err)
	}
}

// registerHandler menangani request registrasi WA
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(RegisterResponse{
			Success: false,
			Message: "Method tidak diizinkan. Gunakan POST",
		})
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{
			Success: false,
			Message: "Format JSON tidak valid: " + err.Error(),
		})
		return
	}

	// Validasi input
	if req.Phone == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{
			Success: false,
			Message: "Field 'phone' wajib diisi",
		})
		return
	}

	if req.NameSubdomain == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{
			Success: false,
			Message: "Field 'name_subdomain' wajib diisi",
		})
		return
	}

	// Buat container
	containerID, port, err := CreateWAContainer(req.Phone, req.NameSubdomain)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(RegisterResponse{
			Success: false,
			Message: "Gagal membuat container: " + err.Error(),
		})
		return
	}

	// Response sukses
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(RegisterResponse{
		Success:       true,
		Message:       "Container berhasil dibuat",
		ContainerID:   containerID,
		Port:          port,
		NameSubdomain: req.NameSubdomain,
	})
}

// getDataDirectory mendapatkan path data directory
// Menggunakan environment variable DATA_DIR jika ada, jika tidak menggunakan ./data
func getDataDirectory() (string, error) {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		// Default ke relative path ./data
		dataDir = "./data"
	}

	// Convert ke absolute path
	absPath, err := filepath.Abs(dataDir)
	if err != nil {
		return "", fmt.Errorf("gagal mendapatkan absolute path: %v", err)
	}

	// Buat directory jika belum ada
	if err := os.MkdirAll(absPath, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat directory: %v", err)
	}

	return absPath, nil
}

// getHostDataDirectory mendapatkan path data directory dari host machine
// Ini diperlukan untuk volume binding saat membuat container dari dalam container
// Mencoba auto-detect dari container mount, atau menggunakan HOST_DATA_DIR jika di-set
func getHostDataDirectory() (string, error) {
	// Cek HOST_DATA_DIR terlebih dahulu (path dari host machine) - manual override
	hostDataDir := os.Getenv("HOST_DATA_DIR")
	if hostDataDir != "" {
		// Convert ke absolute path
		absPath, err := filepath.Abs(hostDataDir)
		if err != nil {
			return "", fmt.Errorf("gagal mendapatkan absolute path dari HOST_DATA_DIR: %v", err)
		}
		return absPath, nil
	}

	// Auto-detect: Inspect container sendiri untuk mendapatkan mount point /data
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return "", fmt.Errorf("gagal membuat docker client: %v", err)
	}

	ctx := context.Background()
	
	// Coba dapatkan container ID dari hostname atau environment variable
	containerID := os.Getenv("HOSTNAME") // Docker set HOSTNAME ke container ID
	if containerID == "" {
		// Fallback: cari container dengan nama waapi-container-manager
		allContainers, err := cli.ContainerList(ctx, container.ListOptions{
			All: true,
		})
		if err == nil {
			for _, c := range allContainers {
				for _, name := range c.Names {
					if name == "/waapi-container-manager" || name == "waapi-container-manager" {
						containerID = c.ID
						break
					}
				}
				if containerID != "" {
					break
				}
			}
		}
	}

	if containerID != "" {
		// Inspect container untuk mendapatkan mount information
		info, err := cli.ContainerInspect(ctx, containerID)
		if err == nil {
			// Cari mount point untuk /data
			for _, mount := range info.Mounts {
				if mount.Destination == "/data" {
					// Untuk bind mount, gunakan Source path
					if mount.Type == "bind" && mount.Source != "" {
						log.Printf("Auto-detect host data directory (bind mount): %s", mount.Source)
						return mount.Source, nil
					}
					// Untuk named volume, kita tidak bisa gunakan karena tidak ada path host
					// Tapi tetap log untuk debugging
					if mount.Type == "volume" {
						log.Printf("Warning: Volume /data menggunakan named volume '%s', tidak dapat auto-detect path host", mount.Name)
					}
				}
			}
		} else {
			log.Printf("Warning: Gagal inspect container %s: %v", containerID, err)
		}
	}

	// Jika auto-detect gagal, berikan error dengan instruksi
	return "", fmt.Errorf("tidak dapat auto-detect host data directory. " +
		"Silakan set environment variable HOST_DATA_DIR ke path absolut dari host machine " +
		"yang sudah di-share di Docker Desktop -> Settings -> Resources -> File Sharing. " +
		"Contoh: export HOST_DATA_DIR=/Users/yourname/path/to/waapi_manager_container/data")
}

// CreateWAContainer membuat container WA dengan phone dan name_subdomain
func CreateWAContainer(phone, nameSubdomain string) (string, int, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return "", 0, err
	}

	ctx := context.Background()

	// Get data directory path untuk operasi file (dari dalam container)
	dataDir, err := getDataDirectory()
	if err != nil {
		return "", 0, fmt.Errorf("gagal mendapatkan data directory: %v", err)
	}

	// Buat subdirectory untuk subdomain (dari dalam container)
	subdomainDir := filepath.Join(dataDir, nameSubdomain)
	if err := os.MkdirAll(subdomainDir, 0755); err != nil {
		return "", 0, fmt.Errorf("gagal membuat subdomain directory: %v", err)
	}

	// Get host data directory path untuk volume binding (dari host machine)
	hostDataDir, err := getHostDataDirectory()
	if err != nil {
		return "", 0, fmt.Errorf("gagal mendapatkan host data directory: %v", err)
	}

	// Generate port random
	rand.Seed(time.Now().UnixNano())
	hostPort := 8000 + rand.Intn(10000)

	// Set environment variables
	env := []string{
		"WA_PHONE=" + phone,
		"PORT=8080",
		"DB_PATH=/data/" + nameSubdomain,
		"SUBDOMAIN=" + nameSubdomain,
	}

	// Config container - menggunakan nameSubdomain sebagai container name
	containerName := "waapi-" + nameSubdomain

	// Volume binding: gunakan host path untuk kompatibilitas dengan Docker Desktop
	// Format: host_path:container_path
	hostSubdomainDir := filepath.Join(hostDataDir, nameSubdomain)
	volumeBinding := fmt.Sprintf("%s:/data/%s", hostSubdomainDir, nameSubdomain)

	resp, err := cli.ContainerCreate(
		ctx,
		&container.Config{
			Image: "waapi-manager:latest",
			Env:   env,
			ExposedPorts: map[nat.Port]struct{}{
				"8080/tcp": {},
			},
		},
		&container.HostConfig{
			PortBindings: nat.PortMap{
				"8080/tcp": []nat.PortBinding{
					{
						HostIP:   "0.0.0.0",
						HostPort: fmt.Sprintf("%d", hostPort),
					},
				},
			},
			Binds: []string{
				volumeBinding,
			},
		},
		&network.NetworkingConfig{},
		nil,
		containerName,
	)

	if err != nil {
		return "", 0, err
	}

	// Start container
	if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return "", 0, err
	}

	return resp.ID, hostPort, nil
}

// GetContainerInfo mendapatkan informasi container berdasarkan name_subdomain
func GetContainerInfo(nameSubdomain string) (*ContainerInfo, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	containerName := "waapi-" + nameSubdomain

	// List all containers and filter by name
	allContainers, err := cli.ContainerList(ctx, container.ListOptions{
		All: true,
	})
	if err != nil {
		return nil, err
	}

	// Filter by name
	var containers []types.Container
	for _, c := range allContainers {
		for _, name := range c.Names {
			if name == "/"+containerName || name == containerName {
				containers = append(containers, c)
				break
			}
		}
	}

	if len(containers) == 0 {
		return nil, fmt.Errorf("container dengan name_subdomain '%s' tidak ditemukan", nameSubdomain)
	}

	container := containers[0]
	info, err := cli.ContainerInspect(ctx, container.ID)
	if err != nil {
		return nil, err
	}

	// Extract environment variables
	var phone string
	for _, env := range info.Config.Env {
		if strings.HasPrefix(env, "WA_PHONE=") {
			phone = strings.TrimPrefix(env, "WA_PHONE=")
			break
		}
	}

	// Extract port
	var port int
	if info.NetworkSettings != nil && len(info.NetworkSettings.Ports["8080/tcp"]) > 0 {
		portBinding := info.NetworkSettings.Ports["8080/tcp"][0]
		fmt.Sscanf(portBinding.HostPort, "%d", &port)
	}

	return &ContainerInfo{
		ContainerID:   container.ID,
		NameSubdomain: nameSubdomain,
		Phone:         phone,
		Port:          port,
		Status:        container.Status,
	}, nil
}

// UpdateWAContainer mengupdate phone dan/atau name_subdomain container
func UpdateWAContainer(nameSubdomain, newPhone, newSubdomain string) (string, int, string, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return "", 0, "", err
	}

	ctx := context.Background()

	// Get container info
	containerInfo, err := GetContainerInfo(nameSubdomain)
	if err != nil {
		return "", 0, "", err
	}

	// Determine values to use
	phoneToUse := containerInfo.Phone
	if newPhone != "" {
		phoneToUse = newPhone
	}

	subdomainToUse := containerInfo.NameSubdomain
	renameContainer := false
	if newSubdomain != "" && newSubdomain != nameSubdomain {
		subdomainToUse = newSubdomain
		renameContainer = true
	}

	// Stop container
	if containerInfo.Status != "exited" {
		timeoutSeconds := 10
		timeout := time.Duration(timeoutSeconds) * time.Second
		if err := cli.ContainerStop(ctx, containerInfo.ContainerID, container.StopOptions{Timeout: &timeoutSeconds}); err != nil {
			log.Printf("Warning: Container mungkin sudah stopped atau error: %v", err)
			// Continue anyway
		}
		// Wait a bit for container to stop
		time.Sleep(timeout)
	}

	// Get container config
	oldContainerInfo, err := cli.ContainerInspect(ctx, containerInfo.ContainerID)
	if err != nil {
		return "", 0, "", fmt.Errorf("gagal inspect container: %v", err)
	}

	// Get old port
	var hostPort int
	if oldContainerInfo.NetworkSettings != nil && len(oldContainerInfo.NetworkSettings.Ports["8080/tcp"]) > 0 {
		portBinding := oldContainerInfo.NetworkSettings.Ports["8080/tcp"][0]
		fmt.Sscanf(portBinding.HostPort, "%d", &hostPort)
	} else {
		// Generate new port if not found
		rand.Seed(time.Now().UnixNano())
		hostPort = 8000 + rand.Intn(10000)
	}

	// Get data directory untuk operasi file (dari dalam container)
	dataDir, err := getDataDirectory()
	if err != nil {
		return "", 0, "", fmt.Errorf("gagal mendapatkan data directory: %v", err)
	}

	// Get host data directory untuk volume binding (dari host machine)
	hostDataDir, err := getHostDataDirectory()
	if err != nil {
		return "", 0, "", fmt.Errorf("gagal mendapatkan host data directory: %v", err)
	}

	// Jika rename, buat directory baru
	subdomainDir := filepath.Join(dataDir, subdomainToUse)
	hostSubdomainDir := filepath.Join(hostDataDir, subdomainToUse)
	if renameContainer {
		// Buat directory baru untuk subdomain baru
		if err := os.MkdirAll(subdomainDir, 0755); err != nil {
			return "", 0, "", fmt.Errorf("gagal membuat subdomain directory: %v", err)
		}
		// Copy data dari directory lama jika perlu
		oldSubdomainDir := filepath.Join(dataDir, nameSubdomain)
		if _, err := os.Stat(oldSubdomainDir); err == nil {
			// Directory lama ada, bisa copy data di sini jika diperlukan
			log.Printf("Info: Directory lama %s masih ada. Data tidak otomatis di-copy ke %s", oldSubdomainDir, subdomainDir)
		}
	}

	// Prepare new environment variables
	env := []string{
		"WA_PHONE=" + phoneToUse,
		"PORT=8080",
		"DB_PATH=/data/" + subdomainToUse,
		"SUBDOMAIN=" + subdomainToUse,
	}

	// Container name
	newContainerName := "waapi-" + subdomainToUse
	// Gunakan host path untuk volume binding
	volumeBinding := fmt.Sprintf("%s:/data/%s", hostSubdomainDir, subdomainToUse)

	// Remove old container
	if err := cli.ContainerRemove(ctx, containerInfo.ContainerID, container.RemoveOptions{}); err != nil {
		return "", 0, "", fmt.Errorf("gagal remove container lama: %v", err)
	}

	// Create new container
	resp, err := cli.ContainerCreate(
		ctx,
		&container.Config{
			Image: "waapi-manager:latest",
			Env:   env,
			ExposedPorts: map[nat.Port]struct{}{
				"8080/tcp": {},
			},
		},
		&container.HostConfig{
			PortBindings: nat.PortMap{
				"8080/tcp": []nat.PortBinding{
					{
						HostIP:   "0.0.0.0",
						HostPort: fmt.Sprintf("%d", hostPort),
					},
				},
			},
			Binds: []string{
				volumeBinding,
			},
		},
		&network.NetworkingConfig{},
		nil,
		newContainerName,
	)

	if err != nil {
		return "", 0, "", fmt.Errorf("gagal create container baru: %v", err)
	}

	// Start container
	if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return "", 0, "", fmt.Errorf("gagal start container: %v", err)
	}

	return resp.ID, hostPort, phoneToUse, nil
}

// updateHandler menangani request update container
func updateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(UpdateResponse{
			Success: false,
			Message: "Method tidak diizinkan. Gunakan PUT",
		})
		return
	}

	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateResponse{
			Success: false,
			Message: "Format JSON tidak valid: " + err.Error(),
		})
		return
	}

	// Validasi input
	if req.NameSubdomain == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateResponse{
			Success: false,
			Message: "Field 'name_subdomain' wajib diisi",
		})
		return
	}

	// Update container
	containerID, port, phone, err := UpdateWAContainer(req.NameSubdomain, req.Phone, req.NewSubdomain)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UpdateResponse{
			Success: false,
			Message: "Gagal update container: " + err.Error(),
		})
		return
	}

	// Determine final subdomain name
	finalSubdomain := req.NameSubdomain
	if req.NewSubdomain != "" {
		finalSubdomain = req.NewSubdomain
	}

	// Response sukses
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(UpdateResponse{
		Success:       true,
		Message:       "Container berhasil diupdate",
		ContainerID:   containerID,
		Port:          port,
		NameSubdomain: finalSubdomain,
		Phone:         phone,
	})
}

// ListAllContainers mendapatkan semua container WAAPI yang ada
func ListAllContainers() ([]ContainerInfo, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	// List all containers
	allContainers, err := cli.ContainerList(ctx, container.ListOptions{
		All: true,
	})
	if err != nil {
		return nil, err
	}

	var waapiContainers []ContainerInfo

	// Filter containers yang memiliki prefix "waapi-"
	for _, c := range allContainers {
		var containerName string
		for _, name := range c.Names {
			// Remove leading slash if present
			cleanName := strings.TrimPrefix(name, "/")
			if strings.HasPrefix(cleanName, "waapi-") {
				containerName = strings.TrimPrefix(cleanName, "waapi-")
				break
			}
		}

		// Skip jika bukan container waapi
		if containerName == "" {
			continue
		}

		// Inspect container untuk mendapatkan detail
		info, err := cli.ContainerInspect(ctx, c.ID)
		if err != nil {
			log.Printf("Warning: Gagal inspect container %s: %v", c.ID, err)
			continue
		}

		// Extract environment variables
		var phone string
		for _, env := range info.Config.Env {
			if strings.HasPrefix(env, "WA_PHONE=") {
				phone = strings.TrimPrefix(env, "WA_PHONE=")
				break
			}
		}

		// Extract port
		var port int
		if info.NetworkSettings != nil && len(info.NetworkSettings.Ports["8080/tcp"]) > 0 {
			portBinding := info.NetworkSettings.Ports["8080/tcp"][0]
			fmt.Sscanf(portBinding.HostPort, "%d", &port)
		}

		waapiContainers = append(waapiContainers, ContainerInfo{
			ContainerID:   c.ID,
			NameSubdomain: containerName,
			Phone:         phone,
			Port:          port,
			Status:        c.Status,
		})
	}

	return waapiContainers, nil
}

// listHandler menangani request list semua container
func listHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(ListResponse{
			Success: false,
			Message: "Method tidak diizinkan. Gunakan GET",
		})
		return
	}

	containers, err := ListAllContainers()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ListResponse{
			Success: false,
			Message: "Gagal mendapatkan list container: " + err.Error(),
		})
		return
	}

	// Response sukses
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ListResponse{
		Success:    true,
		Message:    "Berhasil mendapatkan list container",
		Containers: containers,
		Count:      len(containers),
	})
}

// DeleteWAContainer menghapus container berdasarkan name_subdomain
func DeleteWAContainer(nameSubdomain string) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}

	ctx := context.Background()

	// Get container info
	containerInfo, err := GetContainerInfo(nameSubdomain)
	if err != nil {
		return err
	}

	// Stop container jika masih running
	if containerInfo.Status != "exited" && !strings.Contains(containerInfo.Status, "Exited") {
		timeoutSeconds := 10
		if err := cli.ContainerStop(ctx, containerInfo.ContainerID, container.StopOptions{Timeout: &timeoutSeconds}); err != nil {
			log.Printf("Warning: Gagal stop container: %v", err)
			// Continue anyway untuk force remove
		} else {
			// Wait a bit for container to stop
			time.Sleep(2 * time.Second)
		}
	}

	// Remove container
	if err := cli.ContainerRemove(ctx, containerInfo.ContainerID, container.RemoveOptions{
		Force: true, // Force remove jika masih running
	}); err != nil {
		return fmt.Errorf("gagal menghapus container: %v", err)
	}

	return nil
}

// deleteHandler menangani request delete container
func deleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(DeleteResponse{
			Success: false,
			Message: "Method tidak diizinkan. Gunakan DELETE",
		})
		return
	}

	var req DeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(DeleteResponse{
			Success: false,
			Message: "Format JSON tidak valid: " + err.Error(),
		})
		return
	}

	// Validasi input
	if req.NameSubdomain == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(DeleteResponse{
			Success: false,
			Message: "Field 'name_subdomain' wajib diisi",
		})
		return
	}

	// Delete container
	if err := DeleteWAContainer(req.NameSubdomain); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(DeleteResponse{
			Success: false,
			Message: "Gagal menghapus container: " + err.Error(),
		})
		return
	}

	// Response sukses
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(DeleteResponse{
		Success: true,
		Message: fmt.Sprintf("Container '%s' berhasil dihapus", req.NameSubdomain),
	})
}
