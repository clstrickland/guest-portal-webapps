package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type OmadaAPIService struct {
	baseURL   string
	site      string
	username  string
	password  string
	token     string
	sessionID string
	client    *http.Client
}

type OmadaAuthRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type OmadaAuthResponse struct {
	ErrorCode int `json:"errorCode"`
	Result    struct {
		Token string `json:"token"`
	} `json:"result"`
}

type OmadaAuthRequestParams struct {
	ClientMac string `json:"clientMac"`
	ApMac     string `json:"apMac"`
	SSIDName  string `json:"ssidName"`
	RadioID   string `json:"radioId"`
	Site      string `json:"site"`
	Time      int64  `json:"time"`
	AuthType  int    `json:"authType"`
}

type OmadaAuthResult struct {
	ErrorCode int `json:"errorCode"`
}

type OmadaClientData struct {
	ID        string `json:"id"`
	MAC       string `json:"mac"`
	Name      string `json:"name"`
	IP        string `json:"ip"`
	Valid     bool   `json:"valid"`
	End       int64  `json:"end"`
	Start     int64  `json:"start"`
	Duration  int64  `json:"duration"`
	Wireless  bool   `json:"wireless"`
	SSID      string `json:"ssid"`
	AuthType  int    `json:"authType"`
	Download  int64  `json:"download"`
	Upload    int64  `json:"upload"`
	Permanent bool   `json:"permanent"`
}

type OmadaClientsResponse struct {
	ErrorCode int    `json:"errorCode"`
	Msg       string `json:"msg"`
	Result    struct {
		TotalRows   int               `json:"totalRows"`
		CurrentPage int               `json:"currentPage"`
		CurrentSize int               `json:"currentSize"`
		Data        []OmadaClientData `json:"data"`
	} `json:"result"`
}

type OmadaDisconnectResult struct {
	ErrorCode int `json:"errorCode"`
}

func NewOmadaAPIService() *OmadaAPIService {
	// Create HTTP client with SSL verification control
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: !config.VerifySSL,
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	service := &OmadaAPIService{
		baseURL:  config.GetOmadaBaseURL(),
		site:     config.OmadaSite,
		username: config.OmadaUsername,
		password: config.OmadaPassword,
		client:   client,
	}

	log.Printf("OmadaAPIService initialized with baseURL: %s, site: %s", service.baseURL, service.site)
	return service
}

func (s *OmadaAPIService) getAuthToken() (string, error) {
	if s.token != "" {
		return s.token, nil
	}

	authReq := OmadaAuthRequest{
		Name:     s.username,
		Password: s.password,
	}

	jsonData, err := json.Marshal(authReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal auth request: %v", err)
	}

	log.Printf("Omada auth request URL: %s", s.baseURL+"/hotspot/login")
	log.Printf("Omada auth request body: %s", string(jsonData))

	resp, err := s.client.Post(s.baseURL+"/hotspot/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to authenticate with Omada: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Read response body for debugging
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Omada authentication failed with status: %d, body: %s", resp.StatusCode, string(body))
		return "", fmt.Errorf("service Omada authentication failed with status: %d", resp.StatusCode)
	}

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}
	log.Printf("Omada auth response: %s", string(body))

	var authResp OmadaAuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return "", fmt.Errorf("failed to decode auth response: %v", err)
	}

	if authResp.ErrorCode != 0 {
		return "", fmt.Errorf("service Omada authentication failed with error code: %d", authResp.ErrorCode)
	}

	s.token = authResp.Result.Token

	// Extract session ID from cookies
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "TPOMADA_SESSIONID" {
			s.sessionID = cookie.Value
			log.Printf("Captured TPOMADA_SESSIONID: %s", s.sessionID)
			break
		}
	}

	log.Println("Successfully obtained Omada auth token")
	return s.token, nil
}

func (s *OmadaAPIService) getHeaders() (map[string]string, error) {
	token, err := s.getAuthToken()
	if err != nil {
		return nil, err
	}

	headers := map[string]string{
		"Csrf-Token":    token,
		"Content-Type":  "application/json",
		"Accept":        "*/*",
		"User-Agent":    "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:141.0) Gecko/20100101 Firefox/141.0",
		"Connection":    "keep-alive",
		"Cache-Control": "no-cache",
		"Pragma":        "no-cache",
	}

	// Add session cookie if we have one
	if s.sessionID != "" {
		headers["Cookie"] = fmt.Sprintf("TPOMADA_SESSIONID=%s", s.sessionID)
	}

	return headers, nil
}

func (s *OmadaAPIService) AuthorizeUser(params map[string]interface{}) (bool, string, error) {
	// Convert params to OmadaAuthRequestParams
	authParams := OmadaAuthRequestParams{
		ClientMac: params["clientMac"].(string),
		ApMac:     params["apMac"].(string),
		SSIDName:  params["ssidName"].(string),
		RadioID:   params["radioId"].(string),
		Site:      params["site"].(string),
		Time:      params["time"].(int64),
		AuthType:  4,
	}

	jsonData, err := json.Marshal(authParams)
	if err != nil {
		return false, "", fmt.Errorf("failed to marshal auth params: %v", err)
	}

	headers, err := s.getHeaders()
	if err != nil {
		return false, "", err
	}

	url := s.baseURL + "/hotspot/extPortal/auth"
	log.Printf("Omada AuthorizeUser request URL: %s", url)
	log.Printf("Omada AuthorizeUser request headers: %+v", headers)
	log.Printf("Omada AuthorizeUser request body: %s", string(jsonData))

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return false, "", fmt.Errorf("failed to create request: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return false, "", fmt.Errorf("failed to authorize user: %v", err)
	}
	defer resp.Body.Close()

	log.Printf("Omada AuthorizeUser response status: %d", resp.StatusCode)

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, "", fmt.Errorf("failed to read response body: %v", err)
	}
	log.Printf("Omada AuthorizeUser response body: %s", string(body))

	if resp.StatusCode != http.StatusOK {
		return false, "", fmt.Errorf("authorization failed with status: %d, body: %s", resp.StatusCode, string(body))
	}

	var authResult OmadaAuthResult
	if err := json.Unmarshal(body, &authResult); err != nil {
		return false, "", fmt.Errorf("failed to decode auth result: %v, body: %s", err, string(body))
	}

	if authResult.ErrorCode != 0 {
		log.Printf("Omada authorization failed: %+v", authResult)
		return false, "", nil
	}

	log.Printf("Omada authorization successful, getting clients...")

	// Get client information
	clients, err := s.GetClients()
	if err != nil {
		return false, "", fmt.Errorf("failed to get clients: %v", err)
	}

	// Find the client by MAC address
	for _, client := range clients {
		if client.MAC == authParams.ClientMac {
			log.Printf("Authorized client: %+v", client)
			return true, client.ID, nil
		}
	}

	log.Printf("Client with MAC %s not found in clients list", authParams.ClientMac)
	return false, "", nil
}

func (s *OmadaAPIService) GetClients() ([]OmadaClientData, error) {
	headers, err := s.getHeaders()
	if err != nil {
		return nil, err
	}

	// The site ID might need to be the actual site ID from Omada, not the site name
	// Let's try using the site name first, but log it for debugging
	url := fmt.Sprintf("%s/hotspot/sites/%s/clients?currentPageSize=100000", s.baseURL, s.site)
	log.Printf("Using site ID: %s (this might need to be the actual Omada site ID, not the site name)", s.site)
	log.Printf("Omada GetClients request URL: %s", url)
	log.Printf("Omada GetClients request headers: %+v", headers)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients: %v", err)
	}
	defer resp.Body.Close()

	log.Printf("Omada GetClients response status: %d", resp.StatusCode)

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}
	log.Printf("Omada GetClients response body: %s", string(body))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get clients with status: %d, body: %s", resp.StatusCode, string(body))
	}

	var clientsResp OmadaClientsResponse
	if err := json.Unmarshal(body, &clientsResp); err != nil {
		return nil, fmt.Errorf("failed to decode clients response: %v, body: %s", err, string(body))
	}

	if clientsResp.ErrorCode != 0 {
		return nil, fmt.Errorf("failed to get clients with error code: %d", clientsResp.ErrorCode)
	}

	log.Printf("Omada GetClients success, found %d clients", len(clientsResp.Result.Data))
	return clientsResp.Result.Data, nil
}

func (s *OmadaAPIService) DisconnectClient(clientID string) (bool, error) {
	headers, err := s.getHeaders()
	if err != nil {
		return false, err
	}

	url := fmt.Sprintf("%s/hotspot/sites/%s/cmd/clients/%s/disconnect", s.baseURL, s.site, clientID)
	log.Printf("Omada DisconnectClient request URL: %s", url)
	log.Printf("Omada DisconnectClient request headers: %+v", headers)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to disconnect client: %v", err)
	}
	defer resp.Body.Close()

	log.Printf("Omada DisconnectClient response status: %d", resp.StatusCode)

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("failed to read response body: %v", err)
	}
	log.Printf("Omada DisconnectClient response body: %s", string(body))

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("failed to disconnect client with status: %d, body: %s", resp.StatusCode, string(body))
	}

	var disconnectResult OmadaDisconnectResult
	if err := json.Unmarshal(body, &disconnectResult); err != nil {
		return false, fmt.Errorf("failed to decode disconnect result: %v, body: %s", err, string(body))
	}

	log.Printf("Omada DisconnectClient result: %+v", disconnectResult)
	return disconnectResult.ErrorCode == 0, nil
}

type VoucherService struct {
	omadaService *OmadaAPIService
}

func NewVoucherService() *VoucherService {
	return &VoucherService{
		omadaService: NewOmadaAPIService(),
	}
}

func (s *VoucherService) ValidateAndActivateVoucher(voucher *WiFiVoucher, omadaParams map[string]interface{}) (bool, string, error) {
	// Check if voucher is already activated
	if voucher.Activated != nil {
		return false, "", nil
	}

	// Check if voucher has expired
	if voucher.Expiration != nil && time.Now().After(*voucher.Expiration) {
		return false, "", nil
	}

	// Check if voucher is valid
	if !voucher.Valid() {
		return false, "", nil
	}

	// Calculate session duration
	var sessionDuration float64
	if voucher.Expiration != nil && voucher.Duration != nil {
		timeUntilExpiration := time.Until(*voucher.Expiration).Seconds()
		if timeUntilExpiration < float64(*voucher.Duration) {
			sessionDuration = timeUntilExpiration
		} else {
			sessionDuration = float64(*voucher.Duration)
		}
	} else if voucher.Expiration != nil {
		sessionDuration = time.Until(*voucher.Expiration).Seconds()
	} else if voucher.Duration != nil {
		sessionDuration = float64(*voucher.Duration)
	} else {
		sessionDuration = 0
	}

	// Update omada parameters with session duration
	omadaParams["time"] = int64(sessionDuration * 1000)

	// Authorize user with Omada
	authSuccess, clientID, err := s.omadaService.AuthorizeUser(omadaParams)
	if err != nil {
		return false, "", fmt.Errorf("failed to authorize user: %v", err)
	}

	if authSuccess {
		// Activate voucher
		now := time.Now()
		voucher.Activated = &now
		voucher.MacAddress = omadaParams["clientMac"].(string)
		voucher.OmadaID = clientID

		if err := db.UpdateVoucher(voucher); err != nil {
			return false, "", fmt.Errorf("failed to update voucher: %v", err)
		}

		return true, clientID, nil
	}

	return false, "", nil
}
