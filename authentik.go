package main

import (
	"context"
	"fmt"

	// "io"
	"net/url"
	"regexp"
	"strings"
	"time"

	"goauthentik.io/api/v3"
)

type AuthentikClient struct {
	client *api.APIClient
	config *Config
}

func NewAuthentikClient(config *Config, accessToken string) (*AuthentikClient, error) {
	cfg := api.NewConfiguration()
	parsedURL, err := url.Parse(config.AuthentikURL)
	if err != nil {
		// It's good practice to handle the error from parsing
		return nil, fmt.Errorf("failed to parse Authentik URL: %w", err)
	}
	cfg.Host = parsedURL.Host
	cfg.Scheme = parsedURL.Scheme
	cfg.AddDefaultHeader("Authorization", "Bearer "+accessToken)

	return &AuthentikClient{
		client: api.NewAPIClient(cfg),
		config: config,
	}, nil
}

func (ac *AuthentikClient) GetCurrentUser(ctx context.Context) (*api.SessionUser, error) {
	user, _, err := ac.client.CoreApi.CoreUsersMeRetrieve(ctx).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to get current user: %w", err)
	}
	return user, nil
}

func (ac *AuthentikClient) GetFlowBySlug(ctx context.Context, slug string) (*api.Flow, error) {
	flows, _, err := ac.client.FlowsApi.FlowsInstancesList(ctx).Slug(slug).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to get flow by slug: %w", err)
	}

	if len(flows.Results) == 0 {
		return nil, fmt.Errorf("no flow found with slug: %s", slug)
	}

	return &flows.Results[0], nil
}

func (ac *AuthentikClient) CreateInvitation(ctx context.Context, inviteData *InviteRequest) (*api.Invitation, error) {
	// Generate a snowflake-style name for the invitation (max 50 chars, alphanumeric + dash/underscore)
	invitationName := generateSnowflakeName(inviteData.Email, inviteData.Name)

	// Get flow UUID by slug if configured
	var flowUUID string
	if ac.config.FlowSlug != "" {
		flow, err := ac.GetFlowBySlug(ctx, ac.config.FlowSlug)
		if err != nil {
			return nil, fmt.Errorf("failed to get flow: %w", err)
		}
		flowUUID = flow.GetPk()
	}

	// Set expiration to 3 days from now
	expires := time.Now().AddDate(0, 0, 3)

	// Set SingleUse to true
	singleUse := true

	// Prepare the fixed data for the invitation
	fixedData := map[string]interface{}{
		"email":         inviteData.Email,
		"name":          inviteData.Name, // User's full name
		"username":      inviteData.Username,
		"groups_to_add": inviteData.Groups,
	}

	// Add captive_redirect if enabled
	if inviteData.CaptiveRedirect {
		fixedData["captive_redirect"] = true
	}

	// Create invitation request
	inviteRequest := api.InvitationRequest{
		Name:      invitationName,
		FixedData: fixedData,
		SingleUse: &singleUse,
	}

	// Set flow UUID if we have one
	if flowUUID != "" {
		// Try using the NullableString directly
		nullableFlow := api.NullableString{}
		nullableFlow.Set(&flowUUID)
		inviteRequest.Flow = nullableFlow
	}

	// Set expiration
	nullableExpires := api.NullableTime{}
	nullableExpires.Set(&expires)
	inviteRequest.Expires = nullableExpires

	// Create the invitation
	invitation, _, err := ac.client.StagesApi.StagesInvitationInvitationsCreate(ctx).InvitationRequest(inviteRequest).Execute()
	// body, err := io.ReadAll(httpResponse.Body)
	// fmt.Printf("Response body: %s", string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}
	// else if httpResponse.StatusCode != 201 {
	// 	return nil, fmt.Errorf("failed to create invitation: %s", httpResponse.Status)
	// }

	return invitation, nil
}

func (ac *AuthentikClient) GenerateInviteLink(invitation *api.Invitation) string {
	flowObj := invitation.GetFlowObj()
	slug := flowObj.GetSlug()
	pk := invitation.GetPk()
	return fmt.Sprintf("%s/if/flow/%s/?itoken=%s", ac.config.AuthentikURL, slug, pk)
}

type InviteRequest struct {
	Email           string   `json:"email"`
	Name            string   `json:"name"` // User's full name (goes in fixed_data)
	Username        string   `json:"username"`
	Groups          []string `json:"groups"`
	CaptiveRedirect bool     `json:"captive_redirect,omitempty"`
	Expires         string   `json:"expires,omitempty"`
	Expiring        *bool    `json:"expiring,omitempty"`
}

// generateSnowflakeName creates a unique invitation name that follows the required format:
// - Max 50 characters
// - Only alphanumeric characters, dashes, and underscores
// - Format: invite-{timestamp}-{email-prefix}-{name-prefix}
func generateSnowflakeName(email, userName string) string {
	// Get current timestamp
	timestamp := time.Now().Unix()

	// Clean email prefix (take first part before @, max 10 chars)
	emailPrefix := strings.Split(email, "@")[0]
	if len(emailPrefix) > 10 {
		emailPrefix = emailPrefix[:10]
	}

	// Clean user name (take first word, max 10 chars)
	nameWords := strings.Fields(userName)
	namePrefix := ""
	if len(nameWords) > 0 {
		namePrefix = nameWords[0]
		if len(namePrefix) > 10 {
			namePrefix = namePrefix[:10]
		}
	}

	// Create the base name
	baseName := fmt.Sprintf("invite-%d-%s-%s", timestamp, emailPrefix, namePrefix)

	// Ensure it matches the regex pattern: ^[-a-zA-Z0-9_]+$
	// Remove any characters that don't match
	re := regexp.MustCompile(`[^-a-zA-Z0-9_]`)
	cleanName := re.ReplaceAllString(baseName, "")

	// Ensure it's not longer than 50 characters
	if len(cleanName) > 50 {
		cleanName = cleanName[:50]
	}

	return cleanName
}
