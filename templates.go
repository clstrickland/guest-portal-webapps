package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
)

var templates *template.Template

// InitTemplates loads and parses all HTML templates
func InitTemplates() error {
	var err error

	// Load all template files
	templates, err = template.ParseGlob("templates/*.html")
	if err != nil {
		return err
	}

	// Log the loaded templates for debugging
	log.Printf("Loaded templates successfully")
	for _, tmpl := range templates.Templates() {
		log.Printf("Template: %s", tmpl.Name())
	}
	return nil
}

// renderTemplate renders a template with the given data
func renderTemplate(w http.ResponseWriter, templateName string, data TemplateData) {
	// Set default values
	if data.Title == "" {
		data.Title = "WiFi Portal"
	}

	// Log which template we're trying to render
	log.Printf("Rendering template: %s", templateName)

	// Check if template exists
	tmpl := templates.Lookup(templateName)
	if tmpl == nil {
		log.Printf("Template %s not found", templateName)
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}

	// Execute the specific template, which should call the base template
	var buf bytes.Buffer
	err := templates.ExecuteTemplate(&buf, templateName, data)
	if err != nil {
		log.Printf("Error executing template %s: %v", templateName, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

// renderJSON renders JSON response
func renderJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// Invite templates
const homeTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Combined Portal</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css" rel="stylesheet">
</head>
<body class="bg-light">
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary">
        <div class="container">
            <a class="navbar-brand" href="/">
                <i class="fas fa-wifi me-2"></i>
                Combined Portal
            </a>
            <div class="navbar-nav ms-auto">
                <a class="nav-link" href="/login">
                    <i class="fas fa-sign-in-alt me-1"></i>
                    Login
                </a>
            </div>
        </div>
    </nav>

    <div class="container mt-5">
        <div class="row justify-content-center">
            <div class="col-md-8 text-center">
                <div class="card shadow">
                    <div class="card-body p-5">
                        <i class="fas fa-wifi fa-3x text-primary mb-4"></i>
                        <h1 class="card-title mb-4">Welcome to Combined Portal</h1>
                        <p class="card-text lead mb-4">
                            Manage WiFi access and user invitations in one unified platform.
                        </p>
                        <div class="row mt-4">
                            <div class="col-md-4">
                                <div class="text-center">
                                    <i class="fas fa-wifi fa-2x text-success mb-2"></i>
                                    <h5>WiFi Management</h5>
                                    <p class="text-muted">Manage guest WiFi access and vouchers</p>
                                </div>
                            </div>
                            <div class="col-md-4">
                                <div class="text-center">
                                    <i class="fas fa-user-plus fa-2x text-info mb-2"></i>
                                    <h5>User Invitations</h5>
                                    <p class="text-muted">Generate and manage user invitations</p>
                                </div>
                            </div>
                            <div class="col-md-4">
                                <div class="text-center">
                                    <i class="fas fa-shield-alt fa-2x text-warning mb-2"></i>
                                    <h5>Secure Access</h5>
                                    <p class="text-muted">OAuth2 authentication for admin access</p>
                                </div>
                            </div>
                        </div>
                        <a href="/login" class="btn btn-primary btn-lg mt-4">
                            <i class="fas fa-sign-in-alt me-2"></i>
                            Get Started
                        </a>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
</body>
</html>
`

const inviteTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Create Invitation - Guest Management</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css" rel="stylesheet">
</head>
<body class="bg-light">
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary">
        <div class="container">
            <a class="navbar-brand" href="/management">
                <i class="fas fa-wifi me-2"></i>
                Guest Management
            </a>
            <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavDropdown"
                aria-controls="navbarNavDropdown" aria-expanded="false" aria-label="Toggle navigation">
                <span class="navbar-toggler-icon"></span>
            </button>
            <div class="collapse navbar-collapse" id="navbarNavDropdown">
                <ul class="navbar-nav">
                    <li class="nav-item">
                        <a class="nav-link" href="/management/clients">
                            <i class="fas fa-users me-1"></i>Clients
                        </a>
                    </li>
                    <li class="nav-item dropdown">
                        <a class="nav-link dropdown-toggle" href="#" id="navbarDropdownMenuLink" role="button"
                            data-bs-toggle="dropdown" aria-haspopup="true" aria-expanded="false">
                            <i class="fas fa-ticket-alt me-1"></i>Voucher
                        </a>
                        <div class="dropdown-menu" aria-labelledby="navbarDropdownMenuLink">
                            <a class="dropdown-item" href="/management/voucher/generate">
                                <i class="fas fa-plus me-1"></i>Generate
                            </a>
                            <a class="dropdown-item" href="/management/voucher/manage">
                                <i class="fas fa-list me-1"></i>View
                            </a>
                        </div>
                    </li>
                    <li class="nav-item active">
                        <a class="nav-link" href="/management/invite">
                            <i class="fas fa-user-plus me-1"></i>Invite Manager
                        </a>
                    </li>
                </ul>
                <ul class="navbar-nav ms-auto">
                    <li class="nav-item">
                        <a class="nav-link" href="/oidc/logout">
                            <i class="fas fa-sign-out-alt me-1"></i>Logout
                        </a>
                    </li>
                </ul>
            </div>
        </div>
    </nav>

    <div class="container mt-4">
        <div class="row justify-content-center">
            <div class="col-md-8">
                <div class="card shadow">
                    <div class="card-header bg-white">
                        <h4 class="mb-0">
                            <i class="fas fa-user-plus me-2"></i>
                            Create New Invitation
                        </h4>
                    </div>
                    <div class="card-body">
                        <form id="inviteForm">
                            <div class="row">
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="email" class="form-label">Email Address <span id="email-required" class="text-danger" style="display: none;">*</span></label>
                                        <input type="email" class="form-control" id="email" name="email">
                                        <div class="form-text">Email address for the invited user (required for email delivery)</div>
                                    </div>
                                </div>
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="name" class="form-label">Full Name</label>
                                        <input type="text" class="form-control" id="name" name="name">
                                        <div class="form-text">Full name of the invited user (optional)</div>
                                    </div>
                                </div>
                            </div>

                            <div class="row">
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="username" class="form-label">Username</label>
                                        <input type="text" class="form-control" id="username" name="username">
                                        <div class="form-text">Username for the invited user (optional)</div>
                                    </div>
                                </div>
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="delivery_method" class="form-label">Delivery Method *</label>
                                        <select class="form-select" id="delivery_method" name="delivery_method" required>
                                            <option value="">Select delivery method</option>
                                            <option value="display">Display QR Code & Link</option>
                                            <option value="email" disabled="true">Email (Coming Soon)</option>
                                        </select>
                                        <div class="form-text">How to deliver the invitation</div>
                                    </div>
                                </div>
                            </div>

                            <div class="mb-3">
                                <label class="form-label">Groups</label>
                                <div class="row">
                                    {{range .Groups}}
                                    <div class="col-md-4">
                                        <div class="form-check">
                                            <input class="form-check-input" type="checkbox" name="groups" value="{{.}}" id="group_{{.}}">
                                            <label class="form-check-label" for="group_{{.}}">
                                                {{.}}
                                            </label>
                                        </div>
                                    </div>
                                    {{end}}
                                </div>
                                <div class="form-text">Select groups to assign to the user</div>
                            </div>

                            <!-- CPRA Checkbox (hidden by default) -->
                            <div class="mb-3" id="cpra-section" style="display: none;">
                                <div class="form-check">
                                    <input class="form-check-input" type="checkbox" name="captive_redirect" value="true" id="captive_redirect">
                                    <label class="form-check-label" for="captive_redirect">
                                        <i class="fas fa-wifi me-2"></i>
                                        Use Captive Portal Redirection Assistance at end of enrollment
                                    </label>
                                </div>
                                <div class="form-text">Enables captive portal redirection for WiFi enrollment</div>
                            </div>

                            <div class="d-grid gap-2 d-md-flex justify-content-md-end">
                                <a href="/management" class="btn btn-secondary me-md-2">
                                    <i class="fas fa-times me-2"></i>
                                    Cancel
                                </a>
                                <button type="submit" class="btn btn-primary">
                                    <i class="fas fa-paper-plane me-2"></i>
                                    Create Invitation
                                </button>
                            </div>
                        </form>
                    </div>
                </div>

                <!-- Result Modal -->
                <div class="modal fade" id="resultModal" tabindex="-1">
                    <div class="modal-dialog">
                        <div class="modal-content">
                            <div class="modal-header">
                                <h5 class="modal-title">Invitation Result</h5>
                                <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                            </div>
                            <div class="modal-body" id="resultContent">
                            </div>
                            <div class="modal-footer">
                                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Close</button>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
    <script>
        // Handle conditional email requirement and CPRA section
        document.getElementById('delivery_method').addEventListener('change', function() {
            const emailField = document.getElementById('email');
            const emailRequired = document.getElementById('email-required');
            
            if (this.value === 'email') {
                emailField.required = true;
                emailRequired.style.display = 'inline';
            } else {
                emailField.required = false;
                emailRequired.style.display = 'none';
            }
            
            // Update CPRA section visibility
            updateCPRASection();
        });
        
        // Handle group checkbox changes for CPRA section
        document.querySelectorAll('input[name="groups"]').forEach(function(checkbox) {
            checkbox.addEventListener('change', function() {
                updateCPRASection();
            });
        });
        
        // Initialize email requirement state and CPRA section on page load
        document.addEventListener('DOMContentLoaded', function() {
            const deliveryMethod = document.getElementById('delivery_method');
            if (deliveryMethod.value === 'email') {
                const emailField = document.getElementById('email');
                const emailRequired = document.getElementById('email-required');
                emailField.required = true;
                emailRequired.style.display = 'inline';
            }
            
            // Initialize CPRA section visibility
            updateCPRASection();
        });

        document.getElementById('inviteForm').addEventListener('submit', function(e) {
            e.preventDefault();
            
            // Validate email requirement for email delivery
            const deliveryMethod = document.getElementById('delivery_method').value;
            const email = document.getElementById('email').value;
            
            if (deliveryMethod === 'email' && !email) {
                alert('Email address is required when using email delivery method.');
                return;
            }
            
            const formData = new FormData(this);
            const submitBtn = this.querySelector('button[type="submit"]');
            const originalText = submitBtn.innerHTML;
            
            submitBtn.disabled = true;
            submitBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-2"></i>Creating...';
            
            fetch('/management/invite', {
                method: 'POST',
                headers: {
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: formData
            })
            .then(response => {
                // Check if response is 401 (Unauthorized)
                if (response.status === 401) {
                    return response.json().then(data => {
                        throw new Error('AUTH_REQUIRED');
                    });
                }
                return response.json();
            })
            .then(data => {
                const resultContent = document.getElementById('resultContent');
                
                if (data.success) {
                    let content = '<div class="alert alert-success"><i class="fas fa-check-circle me-2"></i>' + data.message + '</div>';
                    
                    if (data.invite_link) {
                        content += '<div class="mb-3"><label class="form-label">Invitation Link:</label>';
                        content += '<div class="input-group"><input type="text" class="form-control" value="' + data.invite_link + '" readonly>';
                        content += '<button class="btn btn-outline-secondary" type="button" onclick="copyToClipboard(this)"><i class="fas fa-copy"></i></button></div></div>';
                        
                        content += '<div class="text-center"><div id="qrcode"></div></div>';
                    }
                    
                    resultContent.innerHTML = content;
                    
                    if (data.invite_link) {
                        // Generate QR code
                        generateQRCode(data.invite_link);
                    }
                } else {
                    resultContent.innerHTML = '<div class="alert alert-danger"><i class="fas fa-exclamation-circle me-2"></i>Error: ' + data.message + '</div>';
                }
                
                new bootstrap.Modal(document.getElementById('resultModal')).show();
            })
            .catch(error => {
                console.error('Error:', error);
                
                // Check if this is an authentication error
                if (error.message === 'AUTH_REQUIRED') {
                    // Save form data to browser storage
                    saveFormToStorage();
                    
                    // Show session expired popup
                    showSessionExpiredPopup();
                    return;
                }
                
                const resultContent = document.getElementById('resultContent');
                resultContent.innerHTML = '<div class="alert alert-danger"><i class="fas fa-exclamation-circle me-2"></i>An error occurred while creating the invitation.</div>';
                new bootstrap.Modal(document.getElementById('resultModal')).show();
            })
            .finally(() => {
                submitBtn.disabled = false;
                submitBtn.innerHTML = originalText;
            });
        });
        
        // Save form data to browser storage
        function saveFormToStorage() {
            const formData = {
                email: document.getElementById('email').value,
                name: document.getElementById('name').value,
                username: document.getElementById('username').value,
                delivery_method: document.getElementById('delivery_method').value,
                groups: Array.from(document.querySelectorAll('input[name="groups"]:checked')).map(cb => cb.value),
                captive_redirect: document.getElementById('captive_redirect').checked
            };
            localStorage.setItem('inviteFormData', JSON.stringify(formData));
        }
        
        // Restore form data from browser storage
        function restoreFormFromStorage() {
            const savedData = localStorage.getItem('inviteFormData');
            if (savedData) {
                try {
                    const formData = JSON.parse(savedData);
                    
                    if (formData.email) document.getElementById('email').value = formData.email;
                    if (formData.name) document.getElementById('name').value = formData.name;
                    if (formData.username) document.getElementById('username').value = formData.username;
                    if (formData.delivery_method) document.getElementById('delivery_method').value = formData.delivery_method;
                    
                    // Restore groups
                    if (formData.groups && Array.isArray(formData.groups)) {
                        formData.groups.forEach(group => {
                            const checkbox = document.querySelector('input[name="groups"][value="' + group + '"]');
                            if (checkbox) checkbox.checked = true;
                        });
                    }
                    
                    // Restore CPRA checkbox
                    if (formData.captive_redirect) {
                        document.getElementById('captive_redirect').checked = formData.captive_redirect;
                    }
                    
                    // Update email requirement state and CPRA section
                    updateEmailRequirement();
                    updateCPRASection();
                    
                    // Clear storage
                    localStorage.removeItem('inviteFormData');
                    
                    // Show success message
                    showFormRestoredMessage();
                } catch (e) {
                    console.error('Failed to restore form data:', e);
                }
            }
        }
        
        // Show session expired popup
        function showSessionExpiredPopup() {
            const modal = document.createElement('div');
            modal.className = 'modal fade';
            modal.innerHTML = '<div class="modal-dialog"><div class="modal-content"><div class="modal-header"><h5 class="modal-title"><i class="fas fa-exclamation-triangle text-warning me-2"></i>Session Expired</h5></div><div class="modal-body"><p>Your session has expired. Please log in again to continue.</p><p class="text-muted small">Your form data has been saved and will be restored after login.</p></div><div class="modal-footer"><button type="button" class="btn btn-primary" onclick="redirectToLogin()"><i class="fas fa-sign-in-alt me-2"></i>Log In</button></div></div></div>';
            document.body.appendChild(modal);
            new bootstrap.Modal(modal).show();
        }
        
        // Redirect to OIDC authentication with resume parameter
        function redirectToLogin() {
            const currentURL = new URL(window.location.href);
            currentURL.searchParams.set('resume', 'true');
            window.location.href = '/oidc/authenticate?next=' + encodeURIComponent(currentURL.toString());
        }
        
        // Show form restored message
        function showFormRestoredMessage() {
            const alert = document.createElement('div');
            alert.className = 'alert alert-info alert-dismissible fade show';
            alert.innerHTML = '<i class="fas fa-info-circle me-2"></i><strong>Login successful!</strong> Your session has been resumed.<button type="button" class="btn-close" data-bs-dismiss="alert"></button>';
            document.querySelector('.card-body').insertBefore(alert, document.getElementById('inviteForm'));
        }
        
        // Update email requirement based on delivery method
        function updateEmailRequirement() {
            const deliveryMethod = document.getElementById('delivery_method').value;
            const emailField = document.getElementById('email');
            const emailRequired = document.getElementById('email-required');
            
            if (deliveryMethod === 'email') {
                emailField.required = true;
                emailRequired.style.display = 'inline';
            } else {
                emailField.required = false;
                emailRequired.style.display = 'none';
            }
        }
        
        // Update CPRA checkbox visibility
        function updateCPRASection() {
            const deliveryMethod = document.getElementById('delivery_method').value;
            const cpraSection = document.getElementById('cpra-section');
            const captiveRedirectCheckbox = document.getElementById('captive_redirect');
            
            // Get all checked groups
            const checkedGroups = Array.from(document.querySelectorAll('input[name="groups"]:checked')).map(cb => cb.value);
            
            // Check if display method is selected and any CPRA-valid group is checked
            const cpraValidGroups = {{.CPRAValidGroups}};
            const hasValidGroup = checkedGroups.some(group => cpraValidGroups.includes(group));
            
            if (deliveryMethod === 'display' && hasValidGroup) {
                cpraSection.style.display = 'block';
            } else {
                cpraSection.style.display = 'none';
                // Uncheck the CPRA checkbox when hiding the section
                captiveRedirectCheckbox.checked = false;
            }
        }
        
        function copyToClipboard(button) {
            const input = button.parentElement.querySelector('input');
            input.select();
            document.execCommand('copy');
            
            const originalText = button.innerHTML;
            button.innerHTML = '<i class="fas fa-check"></i>';
            setTimeout(() => {
                button.innerHTML = originalText;
            }, 2000);
        }
        
        function generateQRCode(text) {
            // Simple QR code generation using a service
            const qrcodeDiv = document.getElementById('qrcode');
            qrcodeDiv.innerHTML = '<img src="https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=' + encodeURIComponent(text) + '" alt="QR Code" class="img-fluid">';
        }
        
        // Check for resume parameter and restore form data
        document.addEventListener('DOMContentLoaded', function() {
            const urlParams = new URLSearchParams(window.location.search);
            if (urlParams.get('resume') === 'true') {
                restoreFormFromStorage();
            }
        });
    </script>
</body>
</html>
`
