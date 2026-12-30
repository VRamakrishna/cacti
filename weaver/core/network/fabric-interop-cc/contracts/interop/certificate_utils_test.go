/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package main

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io/ioutil"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/ethereum/go-ethereum/crypto/ecies"
	"github.com/golang/protobuf/proto"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/common"
	wtest "github.com/hyperledger-cacti/cacti/weaver/core/network/fabric-interop-cc/libs/testutils"
	"github.com/hyperledger-cacti/cacti/weaver/core/network/fabric-interop-cc/libs/testutils/mocks"
	math "github.com/IBM/mathlib"
	"github.com/sirupsen/logrus"
)

func TestVerifyCertificateChain(t *testing.T) {
	// Happy Corda certificate case
	cert1 := `-----BEGIN CERTIFICATE-----
MIICbTCCAgmgAwIBAgIIYRljUiZaGSkwFAYIKoZIzj0EAwIGCCqGSM49AwEHMGMx
CzAJBgNVBAYTAlVTMREwDwYDVQQHEwhOZXcgWW9yazEOMAwGA1UECxMFQ29yZGEx
FjAUBgNVBAoTDVIzIEhvbGRDbyBMTEMxGTAXBgNVBAMTEENvcmRhIERvb3JtYW4g
Q0EwHhcNMjAwNzI0MDAwMDAwWhcNMjcwNTIwMDAwMDAwWjAvMQswCQYDVQQGEwJH
QjEPMA0GA1UEBwwGTG9uZG9uMQ8wDQYDVQQKDAZQYXJ0eUEwWTATBgcqhkjOPQIB
BggqhkjOPQMBBwNCAASFze6k3tINqGLsKTi0a50RpOUCysno1/1lwIfEqaboauuj
o6Ecfu8X1WnW92VrEZGKslIJzR8R0deOEJvBs0rzo4HQMIHNMB0GA1UdDgQWBBR4
hwLuLgfIZMEWzG4n3AxwfgPbezAPBgNVHRMBAf8EBTADAQH/MAsGA1UdDwQEAwIB
hjATBgNVHSUEDDAKBggrBgEFBQcDAjAfBgNVHSMEGDAWgBTr7i4wFSlArhmYHthv
431/B6LCEzARBgorBgEEAYOKYgEBBAMCAQQwRQYDVR0eAQH/BDswOaA1MDOkMTAv
MQswCQYDVQQGEwJHQjEPMA0GA1UEBwwGTG9uZG9uMQ8wDQYDVQQKDAZQYXJ0eUGh
ADAUBggqhkjOPQQDAgYIKoZIzj0DAQcDSAAwRQIhANXBVAebUsY9AMfjZedNYN14
Wy76Ru5vMSta3Av1d08lAiAi2GZWk5XwJoEYuhQHXsHQLZbXphAVk+Q5tVgMgywj
tQ==
-----END CERTIFICATE-----`

	cert2 := `-----BEGIN CERTIFICATE-----
MIICXjCCAfugAwIBAgIIHVb6wd3RHhIwFAYIKoZIzj0EAwIGCCqGSM49AwEHMFgx
GzAZBgNVBAMMEkNvcmRhIE5vZGUgUm9vdCBDQTELMAkGA1UECgwCUjMxDjAMBgNV
BAsMBWNvcmRhMQ8wDQYDVQQHDAZMb25kb24xCzAJBgNVBAYTAlVLMB4XDTE4MDcx
MDAwMDAwMFoXDTI3MDUyMDAwMDAwMFowYzELMAkGA1UEBhMCVVMxETAPBgNVBAcT
CE5ldyBZb3JrMQ4wDAYDVQQLEwVDb3JkYTEWMBQGA1UEChMNUjMgSG9sZENvIExM
QzEZMBcGA1UEAxMQQ29yZGEgRG9vcm1hbiBDQTBZMBMGByqGSM49AgEGCCqGSM49
AwEHA0IABAPL3qAm4WZms5ciBVoxMQXfK7uTmHRVvWfWQ+QVYP3bMHSguHZRzB3v
7EOE8RZpGDan+w007Xj7XR0+xG9SxmCjgZkwgZYwHQYDVR0OBBYEFOvuLjAVKUCu
GZge2G/jfX8HosITMA8GA1UdEwEB/wQFMAMBAf8wCwYDVR0PBAQDAgGGMCMGA1Ud
JQQcMBoGCCsGAQUFBwMBBggrBgEFBQcDAgYEVR0lADAfBgNVHSMEGDAWgBR8rqnf
uUgBKxOJC5rmRYUcORcHczARBgorBgEEAYOKYgEBBAMCAQEwFAYIKoZIzj0EAwIG
CCqGSM49AwEHA0cAMEQCIBmzQXpnCo9eAxkhwMt0bBr1Q0APJXF0KuBRsFBWAa6S
AiBgx6G8G9Ij7B8+y65ItLKVcs7Kh6Rdnr5/1zB/yPwfrg==
-----END CERTIFICATE-----`

	cert3 := `-----BEGIN CERTIFICATE-----
MIICCTCCAbCgAwIBAgIIcFe0qctqSucwCgYIKoZIzj0EAwIwWDEbMBkGA1UEAwwS
Q29yZGEgTm9kZSBSb290IENBMQswCQYDVQQKDAJSMzEOMAwGA1UECwwFY29yZGEx
DzANBgNVBAcMBkxvbmRvbjELMAkGA1UEBhMCVUswHhcNMTcwNTIyMDAwMDAwWhcN
MjcwNTIwMDAwMDAwWjBYMRswGQYDVQQDDBJDb3JkYSBOb2RlIFJvb3QgQ0ExCzAJ
BgNVBAoMAlIzMQ4wDAYDVQQLDAVjb3JkYTEPMA0GA1UEBwwGTG9uZG9uMQswCQYD
VQQGEwJVSzBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABGlm6LFHrVkzfuUHin36
Jrm1aUMarX/NUZXw8n8gSiJmsZPlUEplJ+f/lzZMky5EZPTtCciG34pnOP0eiMd/
JTCjZDBiMB0GA1UdDgQWBBR8rqnfuUgBKxOJC5rmRYUcORcHczALBgNVHQ8EBAMC
AYYwIwYDVR0lBBwwGgYIKwYBBQUHAwEGCCsGAQUFBwMCBgRVHSUAMA8GA1UdEwEB
/wQFMAMBAf8wCgYIKoZIzj0EAwIDRwAwRAIgDaL4SguKsNeTT7SeUkFdoCBACeG8
GqO4M1KlfimphQwCICiq00hDanT5W8bTLqE7GIGuplf/O8AABlpWrUg6uiUB
-----END CERTIFICATE-----`

	certs := []string{cert3, cert2, cert1}
	cordaCert, err := parseCert("-----BEGIN CERTIFICATE-----\nMIIBwjCCAV+gAwIBAgIIUJkQvmKm35YwFAYIKoZIzj0EAwIGCCqGSM49AwEHMC8x\nCzAJBgNVBAYTAkdCMQ8wDQYDVQQHDAZMb25kb24xDzANBgNVBAoMBlBhcnR5QTAe\nFw0yMDA3MjQwMDAwMDBaFw0yNzA1MjAwMDAwMDBaMC8xCzAJBgNVBAYTAkdCMQ8w\nDQYDVQQHDAZMb25kb24xDzANBgNVBAoMBlBhcnR5QTAqMAUGAytlcAMhAMMKaREK\nhcTgSBMMzK81oPUSPoVmG/fJMLXq/ujSmse9o4GJMIGGMB0GA1UdDgQWBBRMXtDs\nKFZzULdQ3c2DCUEx3T1CUDAPBgNVHRMBAf8EBTADAQH/MAsGA1UdDwQEAwIChDAT\nBgNVHSUEDDAKBggrBgEFBQcDAjAfBgNVHSMEGDAWgBR4hwLuLgfIZMEWzG4n3Axw\nfgPbezARBgorBgEEAYOKYgEBBAMCAQYwFAYIKoZIzj0EAwIGCCqGSM49AwEHA0cA\nMEQCIC7J46SxDDz3LjDNrEPjjwP2prgMEMh7r/gJpouQHBk+AiA+KzXD0d5miI86\nD2mYK4C3tRli3X3VgnCe8COqfYyuQg==\n-----END CERTIFICATE-----")
	require.NoError(t, err)

	err = verifyCertificateChain(cordaCert, certs)
	require.NoError(t, err)
}
func TestParseCert(t *testing.T) {
	// Test: Valid cert (happy case)
	validCert := "-----BEGIN CERTIFICATE-----\nMIICKjCCAdGgAwIBAgIUBFTi56rmjunJiRESpyJW0q4sRL4wCgYIKoZIzj0EAwIw\ncjELMAkGA1UEBhMCVVMxFzAVBgNVBAgTDk5vcnRoIENhcm9saW5hMQ8wDQYDVQQH\nEwZEdXJoYW0xGjAYBgNVBAoTEW9yZzEubmV0d29yazEuY29tMR0wGwYDVQQDExRj\nYS5vcmcxLm5ldHdvcmsxLmNvbTAeFw0yMDA3MjkwNDM1MDBaFw0zNTA3MjYwNDM1\nMDBaMHIxCzAJBgNVBAYTAlVTMRcwFQYDVQQIEw5Ob3J0aCBDYXJvbGluYTEPMA0G\nA1UEBxMGRHVyaGFtMRowGAYDVQQKExFvcmcxLm5ldHdvcmsxLmNvbTEdMBsGA1UE\nAxMUY2Eub3JnMS5uZXR3b3JrMS5jb20wWTATBgcqhkjOPQIBBggqhkjOPQMBBwNC\nAAQONsIOz5o+HhKgSdIOpqGrTcvJ3tADkFsyMg0vV3MSo6gyAq5V23c1grO4X5xU\nY71ZVTPQuokv6/WIQYIaumjDo0UwQzAOBgNVHQ8BAf8EBAMCAQYwEgYDVR0TAQH/\nBAgwBgEB/wIBATAdBgNVHQ4EFgQU1g+tPngh2w8g99z1mwsVbkKjAKkwCgYIKoZI\nzj0EAwIDRwAwRAIgGdSMyEzimoSwjTyF+NmOwOLn4xpeMOhev5idRWpy+ZsCIFKA\n0I8cCd5tw7zTukyjWMJi737K+4zPK6QDKIeql+R1\n-----END CERTIFICATE-----\n"
	_, err := parseCert(validCert)
	require.NoError(t, err)

	// Test: Invalid cert
	partialCert := "MIICKjCCAdGgAwIBAgIUBFTi56rmjunJiRESpyJW0q4sRL4wCgYIKoZIzj0EAwIw\ncjELMAkGA1UEBhMCVVMxFzAVBgNVBAgTDk5vcnRoIENhcm9saW5hMQ8wDQYDVQQH\nEwZEdXJoYW0xGjAYBgNVBAoTEW9yZzEubmV0d29yazEuY29tMR0wGwYDVQQDExRj\nYS5vcmcxLm5ldHdvcmsxLmNvbTAeFw0yMDA3MjkwNDM1MDBaFw0zNTA3MjYwNDM1\nMDBaMHIxCzAJBgNVBAYTAlVTMRcwFQYDVQQIEw5Ob3J0aCBDYXJvbGluYTEPMA0G\nA1UEBxMGRHVyaGFtMRowGAYDVQQKExFvcmcxLm5ldHdvcmsxLmNvbTEdMBsGA1UE\nAxMUY2Eub3JnMS5uZXR3b3JrMS5jb20wWTATBgcqhkjOPQIBBggqhkjOPQMBBwNC\nAAQONsIOz5o+HhKgSdIOpqGrTcvJ3tADkFsyMg0vV3MSo6gyAq5V23c1grO4X5xU\nY71ZVTPQuokv6/WIQYIaumjDo0UwQzAOBgNVHQ8BAf8EBAMCAQYwEgYDVR0TAQH/\nBAgwBgEB/wIBATAdBgNVHQ4EFgQU1g+tPngh2w8g99z1mwsVbkKjAKkwCgYIKoZI\nzj0EAwIDRwAwRAIgGdSMyEzimoSwjTyF+NmOwOLn4xpeMOhev5idRWpy+ZsCIFKA\n0I8cCd5tw7zTukyjWMJi737K+4zPK6QDKIeql+R1\n"
	_, err = parseCert(partialCert)
	require.EqualError(t, err, fmt.Sprintf("Client cert not in a known PEM format"))

	// Test: Empty cert
	emptyString := ""
	_, err = parseCert(emptyString)
	require.EqualError(t, err, fmt.Sprintf("Client cert not in a known PEM format"))
}

func TestIsCertificateWithinExpiry(t *testing.T) {
	now := time.Now()
	threeDays := time.Hour * 24 * 3

	// Test: Within expiry case (happy case)
	x509Cert, err := createCertWithTimeRange(now.Add(-threeDays), now.Add(threeDays), "ecdsa")
	if err != nil {
		fmt.Printf("Parse ERROR %s \n", err.Error())
		t.Fatal(fmt.Sprintf("Parse ERROR %s \n", err.Error()))
	}
	err = isCertificateWithinExpiry(x509Cert)
	require.NoError(t, err)

	// Test: Expired cert case
	x509Cert, err = createCertWithTimeRange(now.Add(-3*threeDays), now.Add(-2*threeDays), "ecdsa")
	if err != nil {
		fmt.Printf("Parse ERROR %s \n", err.Error())
		t.Fatal(fmt.Sprintf("Parse ERROR %s \n", err.Error()))
	}
	err = isCertificateWithinExpiry(x509Cert)
	require.EqualError(t, err, fmt.Sprintf("Cert is invalid"))

	// Test: Not valid yet case
	x509Cert, err = createCertWithTimeRange(now.Add(3*threeDays), now.Add(4*threeDays), "ecdsa")
	if err != nil {
		fmt.Printf("Parse ERROR %s \n", err.Error())
		t.Fatal(fmt.Sprintf("Parse ERROR %s \n", err.Error()))
	}
	err = isCertificateWithinExpiry(x509Cert)
	require.EqualError(t, err, fmt.Sprintf("Cert is invalid"))
}

func TestValidateSignature(t *testing.T) {
	// Test case: Happy case with programatically generated values
	// 1. create ECDSA cert and key
	template := x509.Certificate{
		Subject: pkix.Name{
			CommonName: "example-a.com",
		},
		SerialNumber: big.NewInt(1337),
	}
	certBytes, key, err := createECDSACertAndKeyFromTemplate(template)
	require.NoError(t, err)

	// 2. Sign a message with the ECDSA key
	random := rand.Reader
	hashed, err := computeSHA2Hash([]byte("localhost:9080/network1/mychannel:interop:Read:anonce"), key.PublicKey.Params().BitSize)
	require.NoError(t, err)
	signature, err := ecdsa.SignASN1(random, key, hashed)
	require.NoError(t, err)

	// 3. Generate PEM cert from DER format
	// https://gist.github.com/samuel/8b500ddd3f6118d052b5e6bc16bc4c09
	out := &bytes.Buffer{}
	pem.Encode(out, &pem.Block{Type: "CERTIFICATE", Bytes: certBytes})
	x509Cert, err := parseCert(string(out.Bytes()))
	require.NoError(t, err)

	err = validateSignature("localhost:9080/network1/mychannel:interop:Read:anonce", x509Cert, string(signature))
	require.NoError(t, err)

	// Test case: Trying to validate hashed message with unhashed signature
	msg := "localhost:9080/network1/mychannel:interop:Read:anonce"
	r := rand.Reader
	invalidSignature, err := ecdsa.SignASN1(r, key, []byte(msg))
	require.NoError(t, err)
	err = validateSignature("localhost:9080/network1/mychannel:interop:Read:anonce", x509Cert, string(invalidSignature))
	require.EqualError(t, err, "Signature Verification failed. ECDSA VERIFY")
}

func TestEd25519SignatureValidation(t *testing.T) {
	random := rand.Reader
	pubKey, privKey, err := ed25519.GenerateKey(random)
	message := []byte("Test message")

	hashed, err := computeSHA2Hash(message, 256)
	require.NoError(t, err)
	signature, err := privKey.Sign(random, hashed, crypto.Hash(0))
	require.NoError(t, err)
	err = verifyEd25519Signature(pubKey, hashed, signature)
	require.NoError(t, err)
}

func TestECDSAEncryption(t *testing.T) {
	// Load certificate with embedded public key
	certBytes, _ := ioutil.ReadFile("./test_data/signCertFabric.pem")
	cert, _ := parseCert(string(certBytes))

	// Encrypt some random bytes
	message := []byte("random-message")
	encBytes, err := encryptWithCert(message, cert)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("Original message: %s\n", string(message))
	fmt.Printf("Encrypted message: %s\n", string(encBytes))

	decBytes, err := decryptDataWithPrivKeyFile("./test_data/privKey.pem", encBytes)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("Decrypted message: %s\n", string(decBytes))
	require.Equal(t, message, decBytes)
}

func TestConfidentialInteropPayload(t *testing.T) {
	// Load certificate with embedded public key
	certBytes, _ := ioutil.ReadFile("./test_data/signCertFabric.pem")

	// Generate confidential view with random data
	viewContents := []byte("random-message")
	confBytes, err := generateConfidentialInteropPayloadAndHash_ECIES(viewContents, string(certBytes))
	require.NoError(t, err)

	// Parse result
	var confPayload common.ConfidentialPayload
	err = proto.Unmarshal(confBytes, &confPayload)
	if err != nil {
		t.Fatal(err)
	}
	require.Equal(t, confPayload.HashType, common.ConfidentialPayload_HMAC)

	// Decrypt and validate payload
	decPayload, err := decryptDataWithPrivKeyFile("./test_data/privKey.pem", confPayload.EncryptedPayload)
	if err != nil {
		t.Fatal(err)
	}
	var confPayloadContents common.ConfidentialPayloadContents
	err = proto.Unmarshal(decPayload, &confPayloadContents)
	if err != nil {
		t.Fatal(err)
	}
	require.Equal(t, confPayloadContents.Payload, viewContents)

	// Authenticate hash
	mac := hmac.New(sha256.New, confPayloadContents.Random)
	mac.Write(confPayloadContents.Payload)
	fmac := mac.Sum(nil)
	require.Equal(t, confPayload.Hash, fmac)
}

// dbeTestSetup runs the full DBE parameter setup protocol (Init and VerifyInit, followed by an
// Update and VerifyUpdate by each participant in turn) for 'numOrgs' participants.
// It returns the participants' secrets and the SRS after each update, where srsAfter[v-1]
// is the SRS at version v (i.e., including the updates of participants 1, ..., v).
func dbeTestSetup(t *testing.T, numOrgs int) ([]*math.Zr, []*DistPublicParameters) {
	dbeParams := &DistPublicParameters{}
	initRequest, err := dbeParams.Init(0, numOrgs, []byte("some-seed"))
	require.NoError(t, err)
	dbeParams, err = VerifyInit(initRequest)
	require.NoError(t, err)

	curve := math.Curves[dbeParams.CurveID]
	rand, err := curve.Rand()
	require.NoError(t, err)
	secrets := make([]*math.Zr, numOrgs)
	srsAfter := make([]*DistPublicParameters, numOrgs)
	for i := 0; i < numOrgs; i++ {
		secrets[i] = curve.NewRandomZr(rand)
		updateRequest, err := dbeParams.Update(i + 1, secrets[i])
		require.NoError(t, err)
		require.NotPanics(t, func() { dbeParams, err = VerifyUpdate(dbeParams, updateRequest) })
		require.NoError(t, err)
		srsAfter[i] = dbeParams
	}
	return secrets, srsAfter
}

// requireDBEError asserts that 'f' returns an error containing 'errSubstring' instead of panicking
func requireDBEError(t *testing.T, errSubstring string, f func() ([]byte, error)) {
	t.Helper()
	var out []byte
	var err error
	require.NotPanics(t, func() { out, err = f() })
	require.ErrorContains(t, err, errSubstring)
	require.Nil(t, out)
}

func TestDBEConfidentialInteropPayload(t *testing.T) {
	for _, numOrgs := range []int{1, 2, 3, 5} {
		t.Run(fmt.Sprintf("%d_orgs", numOrgs), func(t *testing.T) {
			secrets, srsAfter := dbeTestSetup(t, numOrgs)
			dbeParamsBytes, err := marshalDistPublicParameters(srsAfter[numOrgs - 1])
			require.NoError(t, err)

			// Encrypt a message
			message := []byte("some-message")
			encryptedMessage, err := generateDBEPayload(uint32(numOrgs), dbeParamsBytes, message)
			require.NoError(t, err)
			var dbeCiphertext common.DBEConfidentialPayload
			require.NoError(t, proto.Unmarshal(encryptedMessage, &dbeCiphertext))
			require.Len(t, dbeCiphertext.Targets, numOrgs)

			// Decrypt the encrypted message by each party in turn
			for i := 0; i < numOrgs; i++ {
				decryptedMessage, err := decryptDBEPayload(numOrgs, i + 1, encryptedMessage, dbeParamsBytes, secrets[i])
				require.NoError(t, err)
				require.Equal(t, message, decryptedMessage)
			}

			// Decryption with a secret other than this party's must return an error
			curve := math.Curves[srsAfter[0].CurveID]
			rand, err := curve.Rand()
			require.NoError(t, err)
			requireDBEError(t, "message authentication failed", func() ([]byte, error) {
				return decryptDBEPayload(numOrgs, 1, encryptedMessage, dbeParamsBytes, curve.NewRandomZr(rand))
			})
			if numOrgs > 1 {
				requireDBEError(t, "message authentication failed", func() ([]byte, error) {
					return decryptDBEPayload(numOrgs, 1, encryptedMessage, dbeParamsBytes, secrets[1])
				})
			}
		})
	}
}

// Before all participants have updated the SRS, only those whose updates are included can decrypt
func TestDBEPartialSRSVersion(t *testing.T) {
	numOrgs := 3
	secrets, srsAfter := dbeTestSetup(t, numOrgs)
	srsVersion := 1
	srsBytes, err := marshalDistPublicParameters(srsAfter[srsVersion - 1])
	require.NoError(t, err)

	message := []byte("some-message")
	encryptedMessage, err := generateDBEPayload(uint32(srsVersion), srsBytes, message)
	require.NoError(t, err)

	decryptedMessage, err := decryptDBEPayload(srsVersion, 1, encryptedMessage, srsBytes, secrets[0])
	require.NoError(t, err)
	require.Equal(t, message, decryptedMessage)

	requireDBEError(t, "local DBE index 2 is invalid for SRS version 1", func() ([]byte, error) {
		return decryptDBEPayload(srsVersion, 2, encryptedMessage, srsBytes, secrets[1])
	})
}

func TestDBEVerifyInitInvalidRequests(t *testing.T) {
	dbeParams := &DistPublicParameters{}
	initRequest, err := dbeParams.Init(0, 1, []byte("some-seed"))
	require.NoError(t, err)

	verifyInit := func(initRequest *InitRequest) error {
		var err error
		require.NotPanics(t, func() { _, err = VerifyInit(initRequest) })
		return err
	}
	require.ErrorContains(t, verifyInit(nil), "bad init request")
	truncated := *initRequest
	truncatedParams := *initRequest.InitDistPublicParameters
	truncatedParams.H = truncatedParams.H[:1]
	truncated.InitDistPublicParameters = &truncatedParams
	require.ErrorContains(t, verifyInit(&truncated), "do not match N = 1")
	emptyParams := DistPublicParameters{N: 1}
	truncated.InitDistPublicParameters = &emptyParams
	require.ErrorContains(t, verifyInit(&truncated), "do not match N = 1")
	badCurve := *initRequest.InitDistPublicParameters
	badCurve.CurveID = len(math.Curves)
	truncated.InitDistPublicParameters = &badCurve
	require.ErrorContains(t, verifyInit(&truncated), "unknown curve ID")
}

func TestDBEVerifyUpdateInvalidRequests(t *testing.T) {
	for _, numOrgs := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d_orgs", numOrgs), func(t *testing.T) {
			dbeParams := &DistPublicParameters{}
			initRequest, err := dbeParams.Init(0, numOrgs, []byte("some-seed"))
			require.NoError(t, err)
			oldParams := initRequest.InitDistPublicParameters
			curve := math.Curves[oldParams.CurveID]
			rand, err := curve.Rand()
			require.NoError(t, err)
			updateRequest, err := oldParams.Update(1, curve.NewRandomZr(rand))
			require.NoError(t, err)

			verifyUpdate := func(old *DistPublicParameters, updateRequest *UpdateRequest) error {
				var err error
				require.NotPanics(t, func() { _, err = VerifyUpdate(old, updateRequest) })
				return err
			}
			require.NoError(t, verifyUpdate(oldParams, updateRequest))

			require.ErrorContains(t, verifyUpdate(oldParams, nil), "bad update request")
			require.ErrorContains(t, verifyUpdate(nil, updateRequest), "bad update request")

			noProof := *updateRequest
			noProof.Proof = nil
			require.ErrorContains(t, verifyUpdate(oldParams, &noProof), "bad update request")

			for _, index := range []int{0, numOrgs + 1} {
				badIndex := *updateRequest
				badIndex.Index = index
				require.ErrorContains(t, verifyUpdate(oldParams, &badIndex), fmt.Sprintf("index %d is not in [1, %d]", index, numOrgs))
			}

			truncatedParams := *updateRequest.NewDistPublicParameters
			truncatedParams.P = truncatedParams.P[:len(truncatedParams.P) - 1]
			truncated := *updateRequest
			truncated.NewDistPublicParameters = &truncatedParams
			require.ErrorContains(t, verifyUpdate(oldParams, &truncated), "bad update request")

			// An update that does not match the proof of knowledge of the secret
			tamperedParams := *updateRequest.NewDistPublicParameters
			tamperedParams.P = append([]*math.G1{}, tamperedParams.P...)
			tamperedParams.P[1] = tamperedParams.P[1].Mul(curve.NewRandomZr(rand))
			tampered := *updateRequest
			tampered.NewDistPublicParameters = &tamperedParams
			require.ErrorContains(t, verifyUpdate(oldParams, &tampered), "invalid ZK proof")
		})
	}
}

func TestGenerateDBEPayloadInvalidInputs(t *testing.T) {
	numOrgs := 2
	_, srsAfter := dbeTestSetup(t, numOrgs)
	srsBytes, err := marshalDistPublicParameters(srsAfter[numOrgs - 1])
	require.NoError(t, err)
	message := []byte("some-message")

	for _, srsVersion := range []uint32{0, uint32(numOrgs + 1)} {
		requireDBEError(t, fmt.Sprintf("invalid DBE SRS version %d", srsVersion), func() ([]byte, error) {
			return generateDBEPayload(srsVersion, srsBytes, message)
		})
	}
	requireDBEError(t, "invalid DBE SRS", func() ([]byte, error) {
		return generateDBEPayload(1, []byte("{}"), message)
	})
	requireDBEError(t, "unexpected end of JSON input", func() ([]byte, error) {
		return generateDBEPayload(1, []byte{}, message)
	})
}

func TestDecryptDBEPayloadInvalidInputs(t *testing.T) {
	for _, numOrgs := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d_orgs", numOrgs), func(t *testing.T) {
			secrets, srsAfter := dbeTestSetup(t, numOrgs)
			srsBytes, err := marshalDistPublicParameters(srsAfter[numOrgs - 1])
			require.NoError(t, err)
			encryptedMessage, err := generateDBEPayload(uint32(numOrgs), srsBytes, []byte("some-message"))
			require.NoError(t, err)
			var dbeCiphertext common.DBEConfidentialPayload
			require.NoError(t, proto.Unmarshal(encryptedMessage, &dbeCiphertext))

			// Build a DBE payload with the given targets and serialized ciphertext
			payload := func(targets []int32, encryptedPayload []byte) []byte {
				payloadBytes, err := proto.Marshal(&common.DBEConfidentialPayload{EncryptedPayload: encryptedPayload, Targets: targets})
				require.NoError(t, err)
				return payloadBytes
			}
			decrypt := func(srsVersion, index int, ciphertext, srs []byte, secret *math.Zr) func() ([]byte, error) {
				return func() ([]byte, error) { return decryptDBEPayload(srsVersion, index, ciphertext, srs, secret) }
			}

			// Invalid local index (e.g., a missing or stale version file) or SRS version
			requireDBEError(t, "local DBE index 0 is invalid", decrypt(numOrgs, 0, encryptedMessage, srsBytes, secrets[0]))
			requireDBEError(t, fmt.Sprintf("local DBE index %d is invalid", numOrgs + 1), decrypt(numOrgs, numOrgs + 1, encryptedMessage, srsBytes, secrets[0]))
			requireDBEError(t, "invalid DBE SRS version 0", decrypt(0, 1, encryptedMessage, srsBytes, secrets[0]))
			requireDBEError(t, fmt.Sprintf("invalid DBE SRS version %d", numOrgs + 1), decrypt(numOrgs + 1, 1, encryptedMessage, srsBytes, secrets[0]))
			requireDBEError(t, "DBE secret is nil", decrypt(numOrgs, 1, encryptedMessage, srsBytes, nil))

			// Invalid SRS
			requireDBEError(t, "invalid DBE SRS", decrypt(numOrgs, 1, encryptedMessage, []byte("{}"), secrets[0]))
			requireDBEError(t, "unexpected end of JSON input", decrypt(numOrgs, 1, encryptedMessage, []byte{}, secrets[0]))

			// Invalid targets (supplied by the source network)
			requireDBEError(t, "has no targets", decrypt(numOrgs, 1, payload(nil, dbeCiphertext.EncryptedPayload), srsBytes, secrets[0]))
			requireDBEError(t, "is not among the DBE ciphertext targets", decrypt(numOrgs, 1, payload([]int32{int32(numOrgs + 3)}, dbeCiphertext.EncryptedPayload), srsBytes, secrets[0]))
			for _, badTarget := range []int32{0, -5, int32(numOrgs + 3)} {
				requireDBEError(t, fmt.Sprintf("DBE target %d is not in [1, %d]", badTarget, numOrgs), decrypt(numOrgs, 1, payload([]int32{1, badTarget}, dbeCiphertext.EncryptedPayload), srsBytes, secrets[0]))
			}

			// Malformed ciphertext (supplied by the source network)
			requireDBEError(t, "C0 or C1 is missing", decrypt(numOrgs, 1, payload([]int32{1}, []byte("{}")), srsBytes, secrets[0]))
			requireDBEError(t, "invalid character", decrypt(numOrgs, 1, payload([]int32{1}, []byte("xx")), srsBytes, secrets[0]))
			var ciphertext Ciphertext
			require.NoError(t, json.Unmarshal(dbeCiphertext.EncryptedPayload, &ciphertext))
			ciphertext.Encryption = []byte{1, 2, 3}
			shortCiphertext, err := json.Marshal(&ciphertext)
			require.NoError(t, err)
			requireDBEError(t, "DBE ciphertext is too short", decrypt(numOrgs, 1, payload([]int32{1}, shortCiphertext), srsBytes, secrets[0]))
			requireDBEError(t, "cannot parse invalid wire-format data", decrypt(numOrgs, 1, []byte("not-a-payload"), srsBytes, secrets[0]))
		})
	}
}

func TestDecryptWithCachedProduct(t *testing.T) {
	for _, numOrgs := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d_orgs", numOrgs), func(t *testing.T) {
			secrets, srsAfter := dbeTestSetup(t, numOrgs)
			dpp := srsAfter[numOrgs - 1]
			publicKey, publicParams, err := GetPublicKeyAndParamsFromDistPublicParams(dpp)
			require.NoError(t, err)
			targets := make([]int, numOrgs)
			for i := range targets {
				targets[i] = i + 1
			}
			message := []byte("some-message")
			ciphertext, err := Encrypt(message, targets, publicKey, publicParams)
			require.NoError(t, err)

			for index := 1; index <= numOrgs; index++ {
				decryptionKey := DistKeyGen(dpp, index, secrets[index - 1])
				decryptedMessage, err := DecryptWithCachedProduct(ciphertext, decryptionKey, index, ComputeProduct(targets, index, publicParams), publicParams)
				require.NoError(t, err)
				require.Equal(t, message, decryptedMessage)
			}

			decryptionKey := DistKeyGen(dpp, 1, secrets[0])
			for _, index := range []int{0, numOrgs + 1} {
				requireDBEError(t, fmt.Sprintf("DBE decrypter index %d is not in [1, %d]", index, numOrgs), func() ([]byte, error) {
					return DecryptWithCachedProduct(ciphertext, decryptionKey, index, ComputeProduct(targets, 1, publicParams), publicParams)
				})
			}
			requireDBEError(t, "DBE cached product is nil", func() ([]byte, error) {
				return DecryptWithCachedProduct(ciphertext, decryptionKey, 1, nil, publicParams)
			})
			requireDBEError(t, "C0 or C1 is missing", func() ([]byte, error) {
				return DecryptWithCachedProduct([]byte("{}"), decryptionKey, 1, ComputeProduct(targets, 1, publicParams), publicParams)
			})
		})
	}
}

// An UpdateRequest may be generated only after the InitRequest has been validated
func TestGenerateDbeUpdateValRequiresValidatedInit(t *testing.T) {
	t.Setenv("CORE_PEER_LOCALMSPID", "Org1MSP")
	interopcc := SmartContract{}
	// Ledger reads, in order: (0) UpdateRequest for the entity, (1) the org's UpdateRequest presence,
	// (2) the InitRequest status, (3) the InitRequest
	for _, initStatus := range [][]byte{nil, []byte(dbeSRSProposed)} {
		ctx, chaincodeStub := wtest.PrepMockStub()
		chaincodeStub.GetStateReturnsOnCall(2, initStatus, nil)
		err := interopcc.GenerateDbeUpdateVal(ctx, 1)
		require.EqualError(t, err, "Invalid transaction. InitRequest not validated yet.")
	}

	// With a validated InitRequest, the check passes and the InitRequest is looked up next
	// (it is absent here, so the call fails before any secret is generated or written)
	ctx, chaincodeStub := wtest.PrepMockStub()
	chaincodeStub.GetStateReturnsOnCall(2, []byte(dbeSRSValidated), nil)
	err := interopcc.GenerateDbeUpdateVal(ctx, 1)
	require.EqualError(t, err, "Invalid transaction. InitRequest not recorded yet.")
	require.Equal(t, 4, chaincodeStub.GetStateCallCount())
}

func generateCertFromTemplate(template x509.Certificate, keyType string) ([]byte, error) {
	random := rand.Reader
	switch keyType {
	case "ed25519":
		pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			fmt.Printf("ed25519 ERROR %s \n", err.Error())
			return nil, err
		}
		certBytes, err := x509.CreateCertificate(random, &template, &template, pubKey, privKey)
		return certBytes, err
	case "rsa":
		testKey, err := rsa.GenerateKey(rand.Reader, 1024)
		if err != nil {
			fmt.Printf("rsa ERROR %s \n", err.Error())
			return nil, err
		}
		certBytes, err := x509.CreateCertificate(random, &template, &template, &testKey.PublicKey, testKey)
		return certBytes, err
	case "ecdsa":
		testKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			fmt.Printf("ecdsa ERROR %s \n", err.Error())
			return nil, err
		}
		certBytes, err := x509.CreateCertificate(random, &template, &template, &testKey.PublicKey, testKey)
		return certBytes, err
	default:
		return nil, fmt.Errorf("Invalid key type")
	}
}

func createCertWithTimeRange(beforeTime time.Time, AfterTime time.Time, keyType string) (*x509.Certificate, error) {
	template := x509.Certificate{
		Subject: pkix.Name{
			CommonName: "example-a.com",
		},
		NotBefore:             beforeTime,
		NotAfter:              AfterTime,
		SerialNumber:          big.NewInt(1337),
		BasicConstraintsValid: true,
	}

	byteCert, err := generateCertFromTemplate(template, keyType)
	if err != nil {
		fmt.Printf("Create ERROR %s \n", err.Error())
		return nil, err

	}
	x509Cert, err := x509.ParseCertificate(byteCert)
	if err != nil {
		fmt.Printf("Parse ERROR %s \n", err.Error())
		return nil, err

	}
	return x509Cert, err

}

func createED25519CertAndKeyFromTemplate(template x509.Certificate) ([]byte, *ed25519.PrivateKey, error) {
	random := rand.Reader

	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Printf("ed25519 ERROR %s \n", err.Error())
		return nil, nil, err
	}
	certBytes, err := x509.CreateCertificate(random, &template, &template, pubKey, privKey)
	return certBytes, &privKey, err

}
func createECDSACertAndKeyFromTemplate(template x509.Certificate) ([]byte, *ecdsa.PrivateKey, error) {
	random := rand.Reader

	testKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fmt.Printf("rsa ERROR %s \n", err.Error())
		return nil, nil, err
	}
	certBytes, err := x509.CreateCertificate(random, &template, &template, &testKey.PublicKey, testKey)
	return certBytes, testKey, err

}

func decryptDataWithPrivKeyFile(privKeyFile string, data []byte) ([]byte, error) {
	// Load decryption key
	signkeyPEM, err := ioutil.ReadFile(privKeyFile)
	if err != nil {
		return nil, err
	}
	signkeyBytes, _ := pem.Decode([]byte(signkeyPEM))
	signkeyPriv, err := x509.ParsePKCS8PrivateKey(signkeyBytes.Bytes)
	if err != nil {
		return nil, err
	}
	signkeyPrivEC := signkeyPriv.(*ecdsa.PrivateKey)
	return decryptDataWithPrivKey(signkeyPrivEC, data)
}

func decryptDataWithPrivKey(privKeyECDSA *ecdsa.PrivateKey, data []byte) ([]byte, error) {
	privKey := ecies.ImportECDSA(privKeyECDSA)
	// Wrap the curve so it satisfies go-ethereum's crypto.EllipticCurve
	// interface (required for point unmarshaling since v1.17.0).
	privKey.PublicKey.Curve = eciesCurve{privKey.PublicKey.Curve}

	// Decrypt response and match
	return privKey.Decrypt(data, nil, nil)
}

// randomDBESecretBytes returns a fresh serialized DBE secret
func randomDBESecretBytes(t *testing.T) []byte {
	curve := math.Curves[0]
	rand, err := curve.Rand()
	require.NoError(t, err)
	secretBytes, err := marshalDBESecret(curve.NewRandomZr(rand))
	require.NoError(t, err)
	return secretBytes
}

// dbeSecretContext returns a transaction context for the given channel, with the DBE secret directory set to 'secretDir'
func dbeSecretContext(t *testing.T, secretDir string, channelID string) *mocks.TransactionContext {
	t.Setenv(dbeSecretDirEnvVar, secretDir)
	ctx, chaincodeStub := wtest.PrepMockStub()
	chaincodeStub.GetChannelIDReturns(channelID)
	return ctx
}

// requireSecretRetrieved asserts that GetSecretKey returns the secret serialized as 'secretBytes'
func requireSecretRetrieved(t *testing.T, ctx *mocks.TransactionContext, secretBytes []byte) {
	t.Helper()
	secret, err := GetSecretKey(ctx)
	require.NoError(t, err)
	retrievedBytes, err := marshalDBESecret(secret)
	require.NoError(t, err)
	require.Equal(t, secretBytes, retrievedBytes)
}

// The DBE secret must never appear in logs or in errors (which are also returned to clients)
func TestDBESecretNotLeaked(t *testing.T) {
	secretBytes := randomDBESecretBytes(t)

	var logs bytes.Buffer
	oldOutput := logrus.StandardLogger().Out
	logrus.SetOutput(&logs)
	t.Cleanup(func() { logrus.SetOutput(oldOutput) })

	// Failure to record the secret (the directory does not exist)
	dbeSecretContext(t, filepath.Join(t.TempDir(), "missing-dir"), "mychannel")
	err := recordSecretInFile("mychannel", secretBytes)
	require.Error(t, err)
	require.NotContains(t, err.Error(), string(secretBytes))
	require.Contains(t, err.Error(), "<hidden>")

	// Successful recording and retrieval of the secret
	ctx := dbeSecretContext(t, t.TempDir(), "mychannel")
	require.NoError(t, recordSecretInFile("mychannel", secretBytes))
	requireSecretRetrieved(t, ctx, secretBytes)

	require.NotContains(t, logs.String(), string(secretBytes))
	require.Contains(t, logs.String(), "<hidden>")
}

// The secret is stored in the directory named by DBE_SECRET_DIR (meant to be a persistent volume)
func TestDBESecretDirFromEnv(t *testing.T) {
	secretDir := t.TempDir()
	secretBytes := randomDBESecretBytes(t)
	ctx := dbeSecretContext(t, secretDir, "mychannel")
	require.NoError(t, recordSecretInFile("mychannel", secretBytes))

	storedBytes, err := os.ReadFile(filepath.Join(secretDir, "secret_mychannel.dbe"))
	require.NoError(t, err)
	require.Equal(t, secretBytes, storedBytes)
	requireSecretRetrieved(t, ctx, secretBytes)
}

// The secret file is readable and writable only by its owner, even if it replaces a file with looser permissions
func TestDBESecretFilePermissions(t *testing.T) {
	secretDir := t.TempDir()
	secretFileName := filepath.Join(secretDir, "secret_mychannel.dbe")
	dbeSecretContext(t, secretDir, "mychannel")

	require.NoError(t, recordSecretInFile("mychannel", randomDBESecretBytes(t)))
	info, err := os.Stat(secretFileName)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())

	require.NoError(t, os.Chmod(secretFileName, 0644))
	require.NoError(t, recordSecretInFile("mychannel", randomDBESecretBytes(t)))
	info, err = os.Stat(secretFileName)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

// The secret file is replaced as a whole (write to a temporary file, then rename), never rewritten in place, and no
// temporary files are left behind
func TestDBESecretFileReplacedAtomically(t *testing.T) {
	secretDir := t.TempDir()
	secretFileName := filepath.Join(secretDir, "secret_mychannel.dbe")
	ctx := dbeSecretContext(t, secretDir, "mychannel")
	oldSecretBytes := randomDBESecretBytes(t)
	require.NoError(t, recordSecretInFile("mychannel", oldSecretBytes))

	// A hard link to the old file still sees the old secret only if the new secret went to a new file
	oldFileLink := filepath.Join(t.TempDir(), "old-secret-link")
	require.NoError(t, os.Link(secretFileName, oldFileLink))
	newSecretBytes := randomDBESecretBytes(t)
	require.NoError(t, recordSecretInFile("mychannel", newSecretBytes))
	linkedBytes, err := os.ReadFile(oldFileLink)
	require.NoError(t, err)
	require.Equal(t, oldSecretBytes, linkedBytes)
	requireSecretRetrieved(t, ctx, newSecretBytes)

	entries, err := os.ReadDir(secretDir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "secret_mychannel.dbe", entries[0].Name())
}

// Each channel has its own DBE group, so its own secret: recording one must not overwrite another
func TestDBESecretPerChannel(t *testing.T) {
	secretDir := t.TempDir()
	secretBytes1 := randomDBESecretBytes(t)
	secretBytes2 := randomDBESecretBytes(t)
	ctx1 := dbeSecretContext(t, secretDir, "channel1")
	ctx2 := dbeSecretContext(t, secretDir, "channel2")
	require.NoError(t, recordSecretInFile("channel1", secretBytes1))
	require.NoError(t, recordSecretInFile("channel2", secretBytes2))

	requireSecretRetrieved(t, ctx1, secretBytes1)
	requireSecretRetrieved(t, ctx2, secretBytes2)

	_, err := GetSecretKey(dbeSecretContext(t, secretDir, "channel3"))
	require.ErrorContains(t, err, "Failed to fetch secret from file")
}

// Channel IDs that are not valid Fabric channel names cannot be used to derive secret file paths
func TestDBESecretInvalidChannelID(t *testing.T) {
	secretDir := t.TempDir()
	for _, channelID := range []string{"", "../mychannel", "my/channel", ".mychannel", "MyChannel"} {
		ctx := dbeSecretContext(t, secretDir, channelID)
		require.ErrorContains(t, recordSecretInFile(channelID, randomDBESecretBytes(t)), "Invalid channel ID", channelID)
		_, err := GetSecretKey(ctx)
		require.ErrorContains(t, err, "Invalid channel ID", channelID)
	}
	entries, err := os.ReadDir(secretDir)
	require.NoError(t, err)
	require.Empty(t, entries)
}
