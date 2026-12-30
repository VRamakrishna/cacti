/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

// writeExtenalState contains the chaincode function to process a response
// from a remote network
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	math "github.com/IBM/mathlib"
	"github.com/golang/protobuf/proto"
	"github.com/hyperledger/fabric-chaincode-go/shim"
	"github.com/hyperledger/fabric-protos-go/peer"
	"github.com/stretchr/testify/require"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/common"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/corda"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/fabric"
	wtest "github.com/hyperledger-cacti/cacti/weaver/core/network/fabric-interop-cc/libs/testutils"
	"github.com/hyperledger-cacti/cacti/weaver/core/network/fabric-interop-cc/libs/testutils/mocks"
	protoV2 "google.golang.org/protobuf/proto"
)


type TestData struct {
	B64View             string      `json:"view64"`
	B64ViewConfidential string      `json:"confidential_view64"`
	B64ViewContents     []string    `json:"confidential_view_content64"`
}

// Fabric view fixtures, along with the CA certificates of the network that produced them
type fabricTestDataSet struct {
	name          string
	viewData1Org  string
	viewData2Orgs string
	caCertOrg1    string
	caCertOrg2    string
}

var fabricTestDataSets = []fabricTestDataSet{
	{
		name:          "current",
		viewData1Org:  "./test_data/fabric_viewdata_1_org.json",
		viewData2Orgs: "./test_data/fabric_viewdata_2_orgs.json",
		caCertOrg1:    "./test_data/fabric_cacert_org1.pem",
		caCertOrg2:    "./test_data/fabric_cacert_org2.pem",
	},
	{
		// Views generated before 'encryptionInfo' was added to 'InteropPayload';
		// they carry 'requestor_certificate' in the (now reserved) field 4
		name:          "legacy",
		viewData1Org:  "./test_data/fabric_viewdata_1_org_legacy.json",
		viewData2Orgs: "./test_data/fabric_viewdata_2_orgs_legacy.json",
		caCertOrg1:    "./test_data/fabric_cacert_org1_legacy.pem",
		caCertOrg2:    "./test_data/fabric_cacert_org2_legacy.pem",
	},
}

func TestWriteExternalState(t *testing.T) {
	for _, dataSet := range fabricTestDataSets {
		t.Run("fabric_"+dataSet.name, func(t *testing.T) {
			testWriteExternalStateFabric(t, dataSet)
		})
	}

	t.Run("corda", testWriteExternalStateCorda)
}

func testWriteExternalStateCorda(t *testing.T) {
	var cordaTestDataBytes, _ = ioutil.ReadFile("./test_data/corda_viewdata.json")
	var cordaTestData TestData
	json.Unmarshal(cordaTestDataBytes, &cordaTestData)
	var cordaRootCACert, _ = ioutil.ReadFile("./test_data/corda_cacert_root.pem")
	var cordaDoormanCACert, _ = ioutil.ReadFile("./test_data/corda_cacert_doorman.pem")
	var cordaNodeCACert, _ = ioutil.ReadFile("./test_data/corda_cacert_node.pem")

	var cordaMember = common.Member{
		Value: "",
		Type:  "certificate",
		Chain: []string{string(cordaRootCACert), string(cordaDoormanCACert), string(cordaNodeCACert)},
	}

	var cordaMembership = common.Membership{
		SecurityDomain: "Corda_Network",
		Members:        map[string]*common.Member{"PartyA": &cordaMember},
	}

	var cordaVerificationPolicy = common.VerificationPolicy{
		SecurityDomain: "Corda_Network",
		Identifiers: []*common.Identifier{{
			Pattern: "localhost:10006#com.cordaSimpleApplication.flow.GetStateByKey:*",
			Policy: &common.Policy{
				Criteria: []string{"PartyA"},
				Type:     "signature",
			},
		}},
	}

	var fabricNetwork = "network1"
	decContentsList := [][]string{{"", ""}}

	// Happy case: Corda
	ctx, chaincodeStub := wtest.PrepMockStub()
	interopcc := SmartContract{}
	// mock all the calls to the chaincode stub
	cordaVerificationPolicyBytes, err := json.Marshal(&cordaVerificationPolicy)
	require.NoError(t, err)
	cordaMembershipBytes, err := json.Marshal(&cordaMembership)
	require.NoError(t, err)
	chaincodeStub.GetStateReturnsOnCall(0, cordaVerificationPolicyBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(1, cordaMembershipBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(2, cordaMembershipBytes, nil)
	chaincodeStub.InvokeChaincodeReturns(peer.Response{
		Status:  200,
		Message: "",
		Payload: []byte("I am a result"),
	})
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{"localhost:9080/Corda_Network/localhost:10006#com.cordaSimpleApplication.flow.GetStateByKey:H"}, []string{cordaTestData.B64View}, decContentsList)
	require.NoError(t, err)
}

func testWriteExternalStateFabric(t *testing.T, dataSet fabricTestDataSet) {
	var fabricNetwork = "network1"
	var fabricRelayEndpoint = "relay-network1:9080"
	var fabricPattern = "mychannel:simplestate:Read:a"
	var fabricViewAddress = fabricRelayEndpoint + "/" + fabricNetwork + "/" + fabricPattern

	fabricTestDataBytes_1_Org, err := ioutil.ReadFile(dataSet.viewData1Org)
	require.NoError(t, err)
	fabricTestDataBytes_2_Orgs, err := ioutil.ReadFile(dataSet.viewData2Orgs)
	require.NoError(t, err)
	var fabricTestData_1_Org, fabricTestData_2_Orgs TestData
	require.NoError(t, json.Unmarshal(fabricTestDataBytes_1_Org, &fabricTestData_1_Org))
	require.NoError(t, json.Unmarshal(fabricTestDataBytes_2_Orgs, &fabricTestData_2_Orgs))

	fabricCaCertNetwork1, err := ioutil.ReadFile(dataSet.caCertOrg1)
	require.NoError(t, err)

	var network1Member = common.Member{
		Value: string(fabricCaCertNetwork1),
		Type:  "ca",
		Chain: []string{},
	}

	fabricCaCertNetwork2, err := ioutil.ReadFile(dataSet.caCertOrg2)
	require.NoError(t, err)

	var network2Member = common.Member{
		Value: string(fabricCaCertNetwork2),
		Type:  "ca",
		Chain: []string{},
	}

	var network1Membership_1_Org = common.Membership{
		SecurityDomain: fabricNetwork,
		Members:        map[string]*common.Member{"Org1MSP": &network1Member},
	}

	var network1VerificationPolicy_1_Org = common.VerificationPolicy{
		SecurityDomain: fabricNetwork,
		Identifiers: []*common.Identifier{{
			Pattern: fabricPattern,
			Policy: &common.Policy{
				Criteria: []string{"Org1MSP"},
				Type:     "signature",
			},
		}},
	}

	var network1Membership_2_Orgs = common.Membership{
		SecurityDomain: fabricNetwork,
		Members:        map[string]*common.Member{"Org1MSP": &network1Member, "Org2MSP": &network2Member},
	}

	var network1VerificationPolicy_2_Orgs = common.VerificationPolicy{
		SecurityDomain: fabricNetwork,
		Identifiers: []*common.Identifier{{
			Pattern: fabricPattern,
			Policy: &common.Policy{
				Criteria: []string{"Org1MSP", "Org2MSP"},
				Type:     "signature",
			},
		}},
	}

	// Happy case: Fabric: 1 Org
	ctx, chaincodeStub := wtest.PrepMockStub()
	interopcc := SmartContract{}
	// mock all the calls to the chaincode stub
	network1VerificationPolicyBytes, err := json.Marshal(&network1VerificationPolicy_1_Org)
	require.NoError(t, err)
	network1MembershipBytes, err := json.Marshal(&network1Membership_1_Org)
	require.NoError(t, err)
	chaincodeStub.GetStateReturnsOnCall(0, network1VerificationPolicyBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(1, network1MembershipBytes, nil)
	chaincodeStub.InvokeChaincodeReturns(peer.Response{
		Status:  200,
		Message: "",
		Payload: []byte("I am a result"),
	})

	decContents := []string{""}
	decContentsList := make([][]string, 1)
	decContentsList[0] = decContents
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_1_Org.B64View}, decContentsList)
	require.NoError(t, err)

	// Test success with encrypted view payload
	chaincodeStub.GetStateReturnsOnCall(2, network1VerificationPolicyBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(3, network1MembershipBytes, nil)
	decContents = fabricTestData_1_Org.B64ViewContents
	decContentsList[0] = decContents
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_1_Org.B64ViewConfidential}, decContentsList)
	require.NoError(t, err)

	// Test failures when invalid or insufficient arguments are supplied
	decContents = []string{""}
	decContentsList[0] = decContents
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{2}, []string{fabricViewAddress}, []string{fabricTestData_1_Org.B64View}, decContentsList)
	require.EqualError(t, err, "Index 2 out of bounds of array (length 2)")

	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{0, 1}, []string{fabricViewAddress}, []string{fabricTestData_1_Org.B64View}, decContentsList)
	require.EqualError(t, err, "Number of argument indices for substitution (2) does not match number of addresses (1)")

	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{}, decContentsList)
	require.EqualError(t, err, "Number of addresses (1) does not match number of views (0)")

	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_1_Org.B64View}, [][]string{})
	require.EqualError(t, err, "Number of addresses (1) does not match number of view contents (0)")

	// Happy case: Fabric: 2 Orgs
	ctx, chaincodeStub = wtest.PrepMockStub()
	interopcc = SmartContract{}
	// mock all the calls to the chaincode stub
	network1VerificationPolicyBytes, err = json.Marshal(&network1VerificationPolicy_2_Orgs)
	require.NoError(t, err)
	network1MembershipBytes, err = json.Marshal(&network1Membership_2_Orgs)
	require.NoError(t, err)
	chaincodeStub.GetStateReturnsOnCall(0, network1VerificationPolicyBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(1, network1MembershipBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(2, network1MembershipBytes, nil)
	chaincodeStub.InvokeChaincodeReturns(peer.Response{
		Status:  200,
		Message: "",
		Payload: []byte("I am a result"),
	})

	decContents = []string{"", ""}
	decContentsList[0] = decContents
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64View}, decContentsList)
	require.NoError(t, err)

	// Test success with encrypted view payload
	chaincodeStub.GetStateReturnsOnCall(3, network1VerificationPolicyBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(4, network1MembershipBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(5, network1MembershipBytes, nil)
	decContents = fabricTestData_2_Orgs.B64ViewContents
	decContentsList[0] = decContents
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64ViewConfidential}, decContentsList)
	require.NoError(t, err)

	// Test failures when invalid or insufficient arguments are supplied
	decContents = []string{"", ""}
	decContentsList[0] = decContents
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{2}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64View}, decContentsList)
	require.EqualError(t, err, "Index 2 out of bounds of array (length 2)")

	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{0, 1}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64View}, decContentsList)
	require.EqualError(t, err, "Number of argument indices for substitution (2) does not match number of addresses (1)")

	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{}, decContentsList)
	require.EqualError(t, err, "Number of addresses (1) does not match number of views (0)")

	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64View}, [][]string{})
	require.EqualError(t, err, "Number of addresses (1) does not match number of view contents (0)")

	// Test case: Invalid cert in Membership
	ctx, chaincodeStub = wtest.PrepMockStub()
	interopcc = SmartContract{}
	network1Membership_2_Orgs.Members["Org1MSP"].Value = "invalid cert"
	invalidMembershipBytes, err := json.Marshal(&network1Membership_2_Orgs)
	require.NoError(t, err)
	chaincodeStub.GetStateReturnsOnCall(0, network1VerificationPolicyBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(1, invalidMembershipBytes, nil)
	chaincodeStub.GetStateReturnsOnCall(2, invalidMembershipBytes, nil)
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64View}, decContentsList)
	require.EqualError(t, err, "VerifyView error: Verify membership failed. Certificate not valid: Client cert not in a known PEM format")

	// Test case: Invalid policy in verification policy
	ctx, chaincodeStub = wtest.PrepMockStub()
	interopcc = SmartContract{}
	network1VerificationPolicy_2_Orgs.Identifiers[0].Pattern = "not matching policy"
	invalidVerificationPolicyBytes, err := json.Marshal(&network1VerificationPolicy_2_Orgs)
	require.NoError(t, err)
	chaincodeStub.GetStateReturnsOnCall(0, invalidVerificationPolicyBytes, nil)
	err = interopcc.WriteExternalState(ctx, fabricNetwork, "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{fabricViewAddress}, []string{fabricTestData_2_Orgs.B64View}, decContentsList)
	require.EqualError(t, err, "VerifyView error: Unable to resolve verification policy: Verification Policy Error: Failed to find verification policy matching view address: " + fabricPattern)
}

// A confidential view without EncryptionInfo must be processed as an ECIES view
func TestExtractDataFromConfidentialViewWithoutEncryptionInfo(t *testing.T) {
	contents := &common.ConfidentialPayloadContents{Payload: []byte("some-data"), Random: []byte("some-random-key")}
	contentsBytes, err := protoV2.Marshal(contents)
	require.NoError(t, err)
	mac := hmac.New(sha256.New, contents.Random)
	mac.Write(contents.Payload)
	confPayloadBytes, err := protoV2.Marshal(&common.ConfidentialPayload{
		EncryptedPayload: []byte("encrypted"),
		HashType:         common.ConfidentialPayload_HMAC,
		Hash:             mac.Sum(nil),
	})
	require.NoError(t, err)
	interopPayloadBytes, err := protoV2.Marshal(&common.InteropPayload{Payload: confPayloadBytes, Confidential: true})
	require.NoError(t, err)
	viewDataBytes, err := protoV2.Marshal(&corda.ViewData{
		NotarizedPayloads: []*corda.ViewData_NotarizedPayload{{Payload: interopPayloadBytes}},
	})
	require.NoError(t, err)
	view := &common.View{Meta: &common.Meta{Protocol: common.Meta_CORDA}, Data: viewDataBytes}

	ctx, _ := wtest.PrepMockStub()
	data, err := ExtractAndValidateDataFromView(&SmartContract{}, ctx, view, []string{base64.StdEncoding.EncodeToString(contentsBytes)})
	require.NoError(t, err)
	require.Equal(t, contents.Payload, data)
}

// DBE (distributed broadcast encryption) view fixtures.
// Here, 'network2' is the source network that generates (and DBE-encrypts) the views,
// and 'network1' is the requesting network, whose orgs form the DBE group and decrypt the views.
type dbeTestData struct {
	B64ViewConfidential string           `json:"confidential_view64"`
	B64DBEPublicParams  string           `json:"dbe_public_params64"` // Latest validated SRS on 'network1' (base64 'DBEKey')
	Participants        []dbeParticipant `json:"dbe_participants"`    // 'network1' orgs whose updates are included in the SRS
}

// A participant (org) in the DBE group, with its index (i.e., its position in the sequence of SRS updates) and its secret
type dbeParticipant struct {
	MspID  string          `json:"msp_id"`
	Index  int             `json:"index"`
	Secret json.RawMessage `json:"secret"`
}

type dbeTestDataSet struct {
	name          string
	viewData      string
	sourceOrgs    []string // MSP IDs of the 'network2' orgs that endorsed the view
	caCerts       []string // CA certificates of 'sourceOrgs', in the same order
	expectedValue string   // Plaintext query response contained in the view
}

var dbeTestDataSets = []dbeTestDataSet{
	{
		name:          "1_org",
		viewData:      "./test_data/fabric_viewdata_dbe_1_org.json",
		sourceOrgs:    []string{"Org1MSP"},
		caCerts:       []string{"./test_data/fabric_cacert_nw2_org1.pem"},
		expectedValue: "17.671",
	},
	{
		name:          "2_orgs",
		viewData:      "./test_data/fabric_viewdata_dbe_2_orgs.json",
		sourceOrgs:    []string{"Org1MSP", "Org2MSP"},
		caCerts:       []string{"./test_data/fabric_cacert_nw2_org1.pem", "./test_data/fabric_cacert_nw2_org2.pem"},
		expectedValue: "17.671",
	},
}

const dbeSourceNetwork = "network2"
// Channel on which the interop chaincode of the requesting (destination) network runs
const dbeChannelID = "mychannel"
const dbePattern = "mychannel:simplestate:Read:Arcturus"
const dbeViewAddress = "relay-network2:9083/" + dbeSourceNetwork + "/" + dbePattern

func loadDBETestData(t *testing.T, dataSet dbeTestDataSet) dbeTestData {
	dataBytes, err := ioutil.ReadFile(dataSet.viewData)
	require.NoError(t, err)
	var data dbeTestData
	require.NoError(t, json.Unmarshal(dataBytes, &data))
	_, srsVersion := dbeSRSOnLedger(t, data)
	require.Len(t, data.Participants, srsVersion, "fixture must list one DBE participant per SRS update")
	return data
}

// dbeSRSOnLedger returns the DBE SRS (public parameters) and version encapsulated in a test fixture
func dbeSRSOnLedger(t *testing.T, data dbeTestData) (*DistPublicParameters, int) {
	dbeKeyBytes, err := base64.StdEncoding.DecodeString(data.B64DBEPublicParams)
	require.NoError(t, err)
	var dbeKey common.DBEKey
	require.NoError(t, protoV2.Unmarshal(dbeKeyBytes, &dbeKey))
	srs, err := unmarshalDistPublicParameters(dbeKey.Srs)
	require.NoError(t, err)
	return srs, int(dbeKey.Version)
}

// prepDBEMockStub makes the test act as a peer of org 'peerMspID', and returns a mock stub backed by a map-based
// ledger (keyed by real composite keys) containing:
// - the verification policy and membership of the source network 'network2',
// - the org record (MSP ID) of each of the given DBE participants, keyed by its index, and
// - unless 'srsStatus' is empty, the requesting network's DBE SRS, recorded as the latest UpdateRequest with status 'srsStatus'
func prepDBEMockStub(t *testing.T, dataSet dbeTestDataSet, data dbeTestData, participants []dbeParticipant, srsStatus string, peerMspID string) (*mocks.TransactionContext, *mocks.ChaincodeStub) {
	ctx, chaincodeStub := wtest.PrepMockStub()
	// shim.GetMSPID() reads CORE_PEER_LOCALMSPID, which wtest.PrepMockStub() sets; so override it afterwards
	t.Setenv("CORE_PEER_LOCALMSPID", peerMspID)
	chaincodeStub.GetChannelIDReturns(dbeChannelID)
	ledger := map[string][]byte{}
	chaincodeStub.CreateCompositeKeyStub = shim.CreateCompositeKey
	chaincodeStub.GetStateStub = func(key string) ([]byte, error) { return ledger[key], nil }
	putState := func(objectType string, attributes []string, value []byte) {
		key, err := shim.CreateCompositeKey(objectType, attributes)
		require.NoError(t, err)
		ledger[key] = value
	}

	members := map[string]*common.Member{}
	for i, org := range dataSet.sourceOrgs {
		caCert, err := ioutil.ReadFile(dataSet.caCerts[i])
		require.NoError(t, err)
		members[org] = &common.Member{Value: string(caCert), Type: "ca", Chain: []string{}}
	}
	membershipBytes, err := json.Marshal(&common.Membership{SecurityDomain: dbeSourceNetwork, Members: members})
	require.NoError(t, err)
	putState(membershipObjectType, []string{dbeSourceNetwork}, membershipBytes)
	verificationPolicyBytes, err := json.Marshal(&common.VerificationPolicy{
		SecurityDomain: dbeSourceNetwork,
		Identifiers: []*common.Identifier{{
			Pattern: dbePattern,
			Policy:  &common.Policy{Criteria: dataSet.sourceOrgs, Type: "signature"},
		}},
	})
	require.NoError(t, err)
	putState(verificationPolicyObjectType, []string{dbeSourceNetwork}, verificationPolicyBytes)

	for _, participant := range participants {
		putState(dbeObjectKey, []string{dbeUpdateSRSOrgKey, strconv.Itoa(participant.Index)}, []byte(participant.MspID))
	}

	if srsStatus != "" {
		srs, version := dbeSRSOnLedger(t, data)
		versionStr := strconv.Itoa(version)
		updateRequestBytes, err := marshalDBEUpdateVal(&UpdateRequest{Index: version, NewDistPublicParameters: srs})
		require.NoError(t, err)
		putState(dbeObjectKey, []string{dbeUpdateSRSLatestEntityIdKey}, []byte(versionStr))
		putState(dbeObjectKey, []string{dbeUpdateSRSKey, versionStr}, updateRequestBytes)
		putState(dbeObjectKey, []string{dbeUpdateSRSStatusKey, versionStr}, []byte(srsStatus))
	}

	chaincodeStub.InvokeChaincodeReturns(peer.Response{Status: 200, Message: "", Payload: []byte("I am a result")})
	return ctx, chaincodeStub
}

// setDBESecretFile points the chaincode's DBE secret directory to a temporary one, holding a secret file with the
// given contents for the channel 'dbeChannelID' (nil means no file)
func setDBESecretFile(t *testing.T, secret []byte) {
	secretDir := t.TempDir()
	t.Setenv(dbeSecretDirEnvVar, secretDir)
	if secret != nil {
		require.NoError(t, os.WriteFile(filepath.Join(secretDir, "secret_"+dbeChannelID+".dbe"), secret, 0600))
	}
}

func writeExternalStateForDBEView(ctx *mocks.TransactionContext, data dbeTestData, numEndorsements int) error {
	interopcc := SmartContract{}
	return interopcc.WriteExternalState(ctx, "simplestate", "mychannel", "Write", []string{"test-key", ""}, []int{1}, []string{dbeViewAddress}, []string{data.B64ViewConfidential}, [][]string{make([]string, numEndorsements)})
}

// requireDBEDecryptionByPeer runs WriteExternalState on a DBE view as a peer of org 'decrypter.MspID' holding
// 'decrypter.Secret', given the participants' org records on the ledger, and checks that the application
// chaincode is invoked with the decrypted value substituted for argument 1
func requireDBEDecryptionByPeer(t *testing.T, dataSet dbeTestDataSet, data dbeTestData, participants []dbeParticipant, decrypter dbeParticipant) {
	setDBESecretFile(t, decrypter.Secret)
	ctx, chaincodeStub := prepDBEMockStub(t, dataSet, data, participants, dbeSRSValidated, decrypter.MspID)
	require.NoError(t, writeExternalStateForDBEView(ctx, data, len(dataSet.sourceOrgs)))
	require.Equal(t, 1, chaincodeStub.InvokeChaincodeCallCount())
	ccName, ccArgs, ccChannel := chaincodeStub.InvokeChaincodeArgsForCall(0)
	require.Equal(t, "simplestate", ccName)
	require.Equal(t, "mychannel", ccChannel)
	require.Equal(t, [][]byte{[]byte("Write"), []byte("test-key"), []byte(dataSet.expectedValue)}, ccArgs)
}

// Each org in the requesting network's DBE group decrypts the DBE-encrypted view (using its own secret, and its
// DBE index as looked up on the ledger), and the decrypted value is passed to the application chaincode
func TestWriteExternalStateDBE(t *testing.T) {
	for _, dataSet := range dbeTestDataSets {
		t.Run(dataSet.name, func(t *testing.T) {
			data := loadDBETestData(t, dataSet)
			for _, participant := range data.Participants {
				t.Run("decrypter_"+participant.MspID, func(t *testing.T) {
					requireDBEDecryptionByPeer(t, dataSet, data, data.Participants, participant)
				})
			}
		})
	}
}

// Orgs may submit DBE updates in any order: an org's DBE index is determined by its org record on the ledger, not by its name
func TestWriteExternalStateDBEArbitraryUpdateOrder(t *testing.T) {
	dataSet := dbeTestDataSets[1]
	data := loadDBETestData(t, dataSet)
	require.Len(t, data.Participants, 2)
	// Model a network in which org 'OrgBMSP' submitted the first update (index 1) and org 'OrgAMSP' the second (index 2)
	reordered := []dbeParticipant{data.Participants[0], data.Participants[1]}
	reordered[0].MspID, reordered[1].MspID = "OrgBMSP", "OrgAMSP"
	for _, participant := range reordered {
		t.Run("decrypter_"+participant.MspID, func(t *testing.T) {
			requireDBEDecryptionByPeer(t, dataSet, data, reordered, participant)
		})
	}
}

// Peers of different orgs that endorse the same WriteExternalState transaction must read the same ledger keys,
// so that their read sets (and hence their endorsements) match
func TestWriteExternalStateDBEReadSetIndependentOfOrg(t *testing.T) {
	dataSet := dbeTestDataSets[1]
	data := loadDBETestData(t, dataSet)
	var readSets [][]string
	for _, participant := range data.Participants {
		setDBESecretFile(t, participant.Secret)
		ctx, chaincodeStub := prepDBEMockStub(t, dataSet, data, data.Participants, dbeSRSValidated, participant.MspID)
		require.NoError(t, writeExternalStateForDBEView(ctx, data, len(dataSet.sourceOrgs)))
		keys := map[string]bool{}
		for i := 0; i < chaincodeStub.GetStateCallCount(); i++ {
			keys[chaincodeStub.GetStateArgsForCall(i)] = true
		}
		readSet := make([]string, 0, len(keys))
		for key := range keys {
			readSet = append(readSet, key)
		}
		sort.Strings(readSet)
		readSets = append(readSets, readSet)
		require.Equal(t, 0, chaincodeStub.GetPrivateDataCallCount())
	}
	require.Len(t, readSets, 2)
	require.NotEmpty(t, readSets[0])
	require.Equal(t, readSets[0], readSets[1])
}

// Failures in DBE decryption of a view must be reported as errors, and the application chaincode must not be invoked
func TestWriteExternalStateDBEFailures(t *testing.T) {
	for _, dataSet := range dbeTestDataSets {
		t.Run(dataSet.name, func(t *testing.T) {
			data := loadDBETestData(t, dataSet)
			_, srsVersion := dbeSRSOnLedger(t, data)
			first := data.Participants[0]
			curve := math.Curves[0]
			rand, err := curve.Rand()
			require.NoError(t, err)
			randomSecret, err := marshalDBESecret(curve.NewRandomZr(rand))
			require.NoError(t, err)
			// The first participant's update recorded after (i.e., not included in) the SRS
			lateFirst := append([]dbeParticipant{}, data.Participants...)
			lateFirst[0].Index = srsVersion + 1

			type failureCase struct {
				name         string
				peerMspID    string
				secret       []byte
				participants []dbeParticipant
				srsStatus    string
				errSubstring string
			}
			cases := []failureCase{
				{"wrong secret", first.MspID, randomSecret, data.Participants, dbeSRSValidated, "Error decrypting DBE-encrypted payload: cipher: message authentication failed"},
				{"secret not available", first.MspID, nil, data.Participants, dbeSRSValidated, "Error retrieving DBE secret"},
				{"malformed secret", first.MspID, []byte("not-a-secret"), data.Participants, dbeSRSValidated, "Error retrieving DBE secret"},
				{"org not in DBE group", "OrgXMSP", first.Secret, data.Participants, dbeSRSValidated, fmt.Sprintf("Org OrgXMSP has no DBE UpdateRequest included in SRS version %d", srsVersion)},
				{"org update not in SRS", first.MspID, first.Secret, lateFirst, dbeSRSValidated, fmt.Sprintf("Org %s has no DBE UpdateRequest included in SRS version %d", first.MspID, srsVersion)},
				{"no org records", first.MspID, first.Secret, nil, dbeSRSValidated, "has no DBE UpdateRequest included"},
				{"no SRS on ledger", first.MspID, first.Secret, data.Participants, "", "No UpdateRequest recorded yet"},
			}
			if srsVersion == 1 {
				// With a single update recorded, there is no earlier validated SRS to fall back on
				cases = append(cases, failureCase{"SRS not validated", first.MspID, first.Secret, data.Participants, dbeSRSProposed, "No UpdateRequest validated on ledger yet"})
			} else {
				// Another org's secret, used by a peer of the first org (and hence with the first org's index)
				cases = append(cases, failureCase{"other org's secret", first.MspID, data.Participants[1].Secret, data.Participants, dbeSRSValidated, "Error decrypting DBE-encrypted payload: cipher: message authentication failed"})
			}

			for _, c := range cases {
				t.Run(strings.ReplaceAll(c.name, " ", "_"), func(t *testing.T) {
					setDBESecretFile(t, c.secret)
					ctx, chaincodeStub := prepDBEMockStub(t, dataSet, data, c.participants, c.srsStatus, c.peerMspID)
					var err error
					require.NotPanics(t, func() { err = writeExternalStateForDBEView(ctx, data, len(dataSet.sourceOrgs)) })
					require.ErrorContains(t, err, c.errSubstring)
					require.Equal(t, 0, chaincodeStub.InvokeChaincodeCallCount())
				})
			}
		})
	}
}

// A DBE view whose endorsements do not satisfy the verification policy must be rejected before any decryption
func TestWriteExternalStateDBEVerificationFailure(t *testing.T) {
	dataSet := dbeTestDataSets[0]
	data := loadDBETestData(t, dataSet)
	setDBESecretFile(t, data.Participants[0].Secret)
	// Use 'network1' CA certificates, which did not issue the 'network2' endorsers' certificates
	wrongCAs := dataSet
	wrongCAs.caCerts = []string{"./test_data/fabric_cacert_org1.pem"}
	ctx, chaincodeStub := prepDBEMockStub(t, wrongCAs, data, data.Participants, dbeSRSValidated, data.Participants[0].MspID)
	err := writeExternalStateForDBEView(ctx, data, len(dataSet.sourceOrgs))
	require.ErrorContains(t, err, "VerifyView error")
	require.Equal(t, 0, chaincodeStub.InvokeChaincodeCallCount())
}

// fabricViewWithInteropPayloads builds a Fabric view with one endorsed proposal response per given interop payload
func fabricViewWithInteropPayloads(t *testing.T, interopPayloads []*common.InteropPayload) *common.View {
	fabricView := &fabric.FabricView{}
	for _, interopPayload := range interopPayloads {
		interopPayloadBytes, err := protoV2.Marshal(interopPayload)
		require.NoError(t, err)
		chaincodeActionBytes, err := proto.Marshal(&peer.ChaincodeAction{Response: &peer.Response{Status: 200, Payload: interopPayloadBytes}})
		require.NoError(t, err)
		fabricView.EndorsedProposalResponses = append(fabricView.EndorsedProposalResponses, &fabric.FabricView_EndorsedProposalResponse{
			Payload: &peer.ProposalResponsePayload{Extension: chaincodeActionBytes},
		})
	}
	viewData, err := protoV2.Marshal(fabricView)
	require.NoError(t, err)
	return &common.View{Meta: &common.Meta{Protocol: common.Meta_FABRIC}, Data: viewData}
}

// requireMismatchErrorHidesPayloads asserts that the error for mismatching decrypted payloads names the mismatching
// endorsements but reveals neither payload (the error is logged, and also returned to the client)
func requireMismatchErrorHidesPayloads(t *testing.T, err error, payloads ...[]byte) {
	t.Helper()
	require.ErrorContains(t, err, "Mismatching payloads in proposal responses: 0, 1")
	for _, payload := range payloads {
		require.NotContains(t, err.Error(), string(payload))
		require.NotContains(t, err.Error(), fmt.Sprintf("%v", payload))
	}
}

// When ECIES-encrypted endorsements decrypt to different payloads, the error must not reveal the decrypted payloads
func TestExtractDataFromViewECIESMismatchHidesPayloads(t *testing.T) {
	payloads := [][]byte{[]byte("confidential-value-A"), []byte("confidential-value-B")}
	var interopPayloads []*common.InteropPayload
	var b64ViewContents []string
	for _, payload := range payloads {
		// Each endorsement is individually valid: its payload hash matches the contents supplied by the client
		random := []byte("random")
		payloadHMAC := hmac.New(sha256.New, random)
		payloadHMAC.Write(payload)
		confidentialPayloadBytes, err := protoV2.Marshal(&common.ConfidentialPayload{HashType: common.ConfidentialPayload_HMAC, Hash: payloadHMAC.Sum(nil)})
		require.NoError(t, err)
		interopPayloads = append(interopPayloads, &common.InteropPayload{Payload: confidentialPayloadBytes, Confidential: true})
		contentsBytes, err := protoV2.Marshal(&common.ConfidentialPayloadContents{Payload: payload, Random: random})
		require.NoError(t, err)
		b64ViewContents = append(b64ViewContents, base64.StdEncoding.EncodeToString(contentsBytes))
	}
	ctx, _ := wtest.PrepMockStub()

	_, err := ExtractAndValidateDataFromView(&SmartContract{}, ctx, fabricViewWithInteropPayloads(t, interopPayloads), b64ViewContents)
	requireMismatchErrorHidesPayloads(t, err, payloads...)
}

// When DBE-encrypted endorsements decrypt to different payloads, the error must not reveal the decrypted payloads
func TestExtractDataFromViewDBEMismatchHidesPayloads(t *testing.T) {
	dataSet := dbeTestDataSets[0]
	data := loadDBETestData(t, dataSet)
	decrypter := data.Participants[0]
	setDBESecretFile(t, decrypter.Secret)
	ctx, _ := prepDBEMockStub(t, dataSet, data, data.Participants, dbeSRSValidated, decrypter.MspID)

	srs, version := dbeSRSOnLedger(t, data)
	srsBytes, err := marshalDistPublicParameters(srs)
	require.NoError(t, err)
	payloads := [][]byte{[]byte("confidential-value-A"), []byte("confidential-value-B")}
	var interopPayloads []*common.InteropPayload
	for _, payload := range payloads {
		dbePayloadBytes, err := generateDBEPayload(uint32(version), srsBytes, payload)
		require.NoError(t, err)
		interopPayloads = append(interopPayloads, &common.InteropPayload{
			Payload:        dbePayloadBytes,
			Confidential:   true,
			EncryptionInfo: &common.EncryptionInfo{Mechanism: common.EncryptionMechanism_DBE},
		})
	}

	_, err = ExtractAndValidateDataFromView(&SmartContract{}, ctx, fabricViewWithInteropPayloads(t, interopPayloads), make([]string, len(payloads)))
	requireMismatchErrorHidesPayloads(t, err, payloads...)
}
