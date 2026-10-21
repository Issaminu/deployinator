package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"os/exec"
	"regexp"

	"github.com/gin-gonic/gin"
)

type Status struct {
	statusCode int
	message    string
}

// projectNamePattern accepts one path segment of letters, digits, "-" and "_".
// A project name with "." or "/" could select a script outside the deploy_scripts directory.
var projectNamePattern = regexp.MustCompile(`^/[A-Za-z0-9_-]+$`)

func handleProjectDeploy(c *gin.Context) {
	projectName := c.Param("projectName")
	log.Printf("Received request to deploy project %q", projectName)

	if !projectNamePattern.MatchString(projectName) {
		log.Printf("Project name %q is not valid", projectName)
		c.AbortWithStatus(404)
		return
	}

	scriptPath := "./deploy_scripts" + projectName + ".sh"
	_, err := os.Stat(scriptPath)
	if os.IsNotExist(err) {
		log.Printf("Deploy script %s does not exist", scriptPath)
		c.AbortWithStatus(404)
		return
	}
	if err != nil {
		log.Printf("Unable to stat deploy script %s: %s", scriptPath, err)
		c.AbortWithStatus(500)
		return
	}

	// Special handling for deployinator, as it needs to respond to the request before running it's own deploy script
	if projectName == "/deployinator" {
		c.String(200, "Attempting to deploy Deployinator")
		go deployProject(scriptPath)
	} else {
		result := deployProject(scriptPath)
		c.String(result.statusCode, result.message)
	}
}

func deployProject(scriptPath string) Status {
	scriptStatus := make(chan Status)
	go runDeployScript(scriptPath, scriptStatus)
	result := <-scriptStatus
	return result
}

func runDeployScript(scriptPath string, status chan Status) {
	cmd := exec.Command("/bin/bash", scriptPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		if gin.Mode() == gin.ReleaseMode {
			status <- Status{500, "Error running deploy script"}
		} else {
			status <- Status{500, "Error running deploy script: " + err.Error()}
		}
		log.Printf("Error running deploy script %s: %s", scriptPath, err)
		return
	}
	status <- Status{200, "Deploy script finished"}
}

func validateSecret(c *gin.Context) {
	reqSecret := getSignatureHeader(c)
	if reqSecret == "" {
		log.Print("No signature header found")
		c.AbortWithStatus(401)
		return
	}

	// An empty key would let anyone compute a valid signature.
	realSecret := os.Getenv("SECRET_KEY")
	if realSecret == "" {
		log.Print("SECRET_KEY is not set or is empty")
		c.AbortWithStatus(500)
		return
	}

	payloadBody, err := getPayloadBody(c)
	if err != nil {
		log.Printf("Error getting payload body: %s", err)
		c.AbortWithStatus(500)
		return
	}

	if err := verifySignature(payloadBody, realSecret, reqSecret); err != nil {
		log.Printf("Error verifying signature: %s", err)
		c.AbortWithStatus(401)
		return
	}
}

// verifySignature verifies that the payload was sent from GitHub by validating the SHA256 signature.
func verifySignature(payloadBody []byte, secretToken string, signatureHeader string) error {

	// Create a new HMAC using the secret token and SHA256 hash
	h := hmac.New(sha256.New, []byte(secretToken))
	h.Write(payloadBody)
	expectedSignature := "sha256=" + hex.EncodeToString(h.Sum(nil))

	// Compare the expected signature with the provided signature header
	if !hmac.Equal([]byte(expectedSignature), []byte(signatureHeader)) {
		return errors.New("request signatures didn't match")
	}

	return nil
}

func getPayloadBody(c *gin.Context) ([]byte, error) {
	payloadBody, err := c.GetRawData()
	if err != nil {
		return nil, err
	}
	return payloadBody, nil
}

func getSignatureHeader(c *gin.Context) string {
	return c.GetHeader("X-Hub-Signature-256")
}
