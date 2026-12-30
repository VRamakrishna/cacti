/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/hyperledger/fabric-chaincode-go/shim"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
	"github.com/hyperledger/fabric-protos-go/msp"
	"github.com/hyperledger/fabric-protos-go/peer"
	log "github.com/sirupsen/logrus"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/common"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/corda"
	"github.com/hyperledger-cacti/cacti/weaver/common/protos-go/v3/fabric"
	protoV2 "google.golang.org/protobuf/proto"
)

type interop interface {
	WriteExternalState(state string) error
}

// Extract data (i.e., query response) from view
// TODO - Also take verification policy as parameter and determine if enough matching responses exist (current logic mandates unanimity among payloads)
func ExtractAndValidateDataFromView(s *SmartContract, ctx contractapi.TransactionContextInterface, view *common.View, b64ViewContentList []string) ([]byte, error) {
	var interopPayloadList []*common.InteropPayload
	if view.Meta.Protocol == common.Meta_FABRIC {
		var fabricViewData fabric.FabricView
		err := protoV2.Unmarshal(view.Data, &fabricViewData)
		if err != nil {
			return nil, logThenErrorf("FabricView Unmarshal error: %s", err)
		}
		interopPayloadList = make([]*common.InteropPayload, len(fabricViewData.EndorsedProposalResponses))
		for i, endorsedProposalResponse := range fabricViewData.EndorsedProposalResponses {
			var chaincodeAction peer.ChaincodeAction
			err = proto.Unmarshal(endorsedProposalResponse.Payload.Extension, &chaincodeAction)
			if err != nil {
				return nil, logThenErrorf("Unable to Unmarshal ChaincodeAction: %s", err.Error())
			}
			var interopPayload common.InteropPayload
			err = protoV2.Unmarshal(chaincodeAction.Response.Payload, &interopPayload)
			if err != nil {
				return nil, logThenErrorf("Unable to Unmarshal interopPayload: %s", err.Error())
			}
			interopPayloadList[i] = &interopPayload
		}
	} else if view.Meta.Protocol == common.Meta_CORDA {
		var cordaViewData corda.ViewData
		err := protoV2.Unmarshal(view.Data, &cordaViewData)
		if err != nil {
			return nil, logThenErrorf("CordaView Unmarshal error: %s", err)
		}
		interopPayloadList = make([]*common.InteropPayload, len(cordaViewData.NotarizedPayloads))
		for i, notarizedPayload := range cordaViewData.NotarizedPayloads {
			var interopPayload common.InteropPayload
			err = protoV2.Unmarshal(notarizedPayload.Payload, &interopPayload)
			if err != nil {
				return nil, logThenErrorf("Unable to Unmarshal interopPayload: %s", err.Error())
			}
			interopPayloadList[i] = &interopPayload
		}
	} else {
		return nil, logThenErrorf("Cannot extract data from view; unsupported DLT type: %+v", view.Meta.Protocol)
	}

	var payloadConfidential bool
	var viewPayload []byte
	funcStartTime := time.Now()
	for i, interopPayload := range interopPayloadList {
		// If view data is encrypted, match it to supplied decrypted data using the hash in the view payload
		if interopPayload.Confidential {
			// The getters are nil-safe: a missing 'EncryptionInfo' defaults to ECIES
			encryptionMechanism := interopPayload.GetEncryptionInfo().GetMechanism()
			if encryptionMechanism == common.EncryptionMechanism_ECIES {
				// Unmarshal the (decrypted) confidential payload contents supplied by the caller
				viewB64ContentBytes, err := base64.StdEncoding.DecodeString(b64ViewContentList[i])
				if err != nil {
					return nil, logThenErrorf("Unable to base64 decode decrypted view content: %s", err.Error())
				}
				var confidentialPayloadContents common.ConfidentialPayloadContents
				err = protoV2.Unmarshal(viewB64ContentBytes, &confidentialPayloadContents)
				if err != nil {
					return nil, logThenErrorf("ConfidentialPayloadContents Unmarshal error: %s", err)
				}
				var confidentialPayload common.ConfidentialPayload
				err = protoV2.Unmarshal(interopPayload.Payload, &confidentialPayload)
				if err != nil {
					return nil, logThenErrorf("ConfidentialPayload Unmarshal error: %s", err)
				}
				if i == 0 {
					if len(b64ViewContentList) != len(interopPayloadList) {
						return nil, logThenErrorf("Number of decrypted payloads (%d) does not match number of view contents (%d)", len(b64ViewContentList), len(interopPayloadList))
					}
					payloadConfidential = true
					viewPayload = confidentialPayloadContents.Payload
				} else if !payloadConfidential {
					return nil, logThenErrorf("Mismatching confidentiality flags among interop payloads")
				} else if !bytes.Equal(viewPayload, confidentialPayloadContents.Payload) {
					// TEST CODE below: uncomment only if you need to debug during testing
					//fmt.Printf("Mismatching payloads: 0 - %+v, %d - %+v\n", viewPayload, i, confidentialPayloadContents.Payload)
					return nil, logThenErrorf("Mismatching payloads in proposal responses: 0, %d", i)
				}
				if confidentialPayload.HashType == common.ConfidentialPayload_HMAC {
					payloadHMAC := hmac.New(sha256.New, confidentialPayloadContents.Random)
					payloadHMAC.Write(confidentialPayloadContents.Payload)
					payloadHMACBytes := payloadHMAC.Sum(nil)
					if !bytes.Equal(confidentialPayload.Hash, payloadHMACBytes) {
						return nil, logThenErrorf("View payload hash does not match hash of data submitted by client")
					}
				} else {
					return nil, logThenErrorf("Unsupported hash type in interop view payload: %+v", confidentialPayload.HashType)
				}
			} else if encryptionMechanism == common.EncryptionMechanism_DBE {
				// Unmarshal the DBE payload contents supplied by the caller
				var dbeConfidentialPayload common.DBEConfidentialPayload
				err := protoV2.Unmarshal(interopPayload.Payload, &dbeConfidentialPayload)
				if err != nil {
					return nil, logThenErrorf("DBEConfidentialPayload Unmarshal error: %s", err)
				}
				// Decrypt the DBE-encrypted payload
				secret, err := GetSecretKey(ctx)
				if err != nil {
					return nil, logThenErrorf("Error retrieving DBE secret: %s", err)
				}
				dbeParamsAndVersionBytes64, err := s.GetDbeUpdatePublicParams(ctx)
				// TEST CODE below: uncomment only if you need to generate artifacts in 'test_data/' for unit testing
				//fmt.Printf("DBE Public Params: %s\n", dbeParamsAndVersionBytes64)
				if err != nil {
					return nil, err
				}
				dbeParamsAndVersionBytes, err := base64.StdEncoding.DecodeString(dbeParamsAndVersionBytes64)
				if err != nil {
					return nil, logThenErrorf("Unable to base64 decode latest DBE SRS on ledger: %s", err.Error())
				}
				var dbeParamsAndVersion common.DBEKey
				err = protoV2.Unmarshal(dbeParamsAndVersionBytes, &dbeParamsAndVersion)
				if err != nil {
					return nil, logThenErrorf("DBEKey Unmarshal error: %s", err)
				}
				dbeParamsUpdateLocalVersion, err := GetDbeUpdateLocalVersion(ctx, int(dbeParamsAndVersion.Version))
				if err != nil {
					return nil, err
				}
				decryptedPayload, err := decryptDBEPayload(int(dbeParamsAndVersion.Version), dbeParamsUpdateLocalVersion, interopPayload.Payload, dbeParamsAndVersion.Srs, secret)
				if err != nil {
					return nil, logThenErrorf("Error decrypting DBE-encrypted payload: %s", err)
				}
				if i == 0 {
					payloadConfidential = true
					viewPayload = decryptedPayload
				} else if !payloadConfidential {
					return nil, logThenErrorf("Mismatching confidentiality flags among interop payloads")
				} else if !bytes.Equal(viewPayload, decryptedPayload) {
					// TEST CODE below: uncomment only if you need to debug during testing
					//fmt.Printf("Mismatching payloads: 0 - %+v, %d - %+v\n", viewPayload, i, decryptedPayload)
					return nil, logThenErrorf("Mismatching payloads in proposal responses: 0, %d", i)
				}
			} else {
				return nil, logThenErrorf("Unknown or unsupported encryption mechanism in interop payload: %+v", encryptionMechanism)
			}
		} else {
			if i == 0 {
				viewPayload = interopPayload.Payload
				payloadConfidential = false
			} else if payloadConfidential {
				return nil, logThenErrorf("Mismatching confidentiality flags among interop payloads")
			} else if !bytes.Equal(viewPayload, interopPayload.Payload) {
				return nil, logThenErrorf("Mismatching payloads in proposal responses: 0 - %+v, %d - %+v", viewPayload, i, interopPayload.Payload)
			}
		}
	}
	funcExecutionTime := time.Since(funcStartTime)
	fmt.Printf("EXTRACT_EXTERNAL_STATE: %+v\n", funcExecutionTime)
	return viewPayload, nil
}

// Validate view against address, and extract data (i.e., query response) from view
func (s *SmartContract) ParseAndValidateView(ctx contractapi.TransactionContextInterface, address, b64ViewProto string, b64ViewContentList []string) (string, error) {
	viewB64Bytes, err := base64.StdEncoding.DecodeString(b64ViewProto)
	if err != nil {
		return "", logThenErrorf("Unable to base64 decode data: %s", err.Error())
	}
	var view common.View
	err = protoV2.Unmarshal(viewB64Bytes, &view)
	if err != nil {
		return "", logThenErrorf("View Unmarshal error: %s", err)
	}

	// 1. Verify proof
	err = s.VerifyView(ctx, b64ViewProto, address)
	if err != nil {
		log.Errorf("Proof obtained from foreign network for query '%s' is INVALID", address)
		return "", logThenErrorf("VerifyView error: %s", err)
	}

	// 2. Extract response data for consumption by application chaincode
	viewData, err := ExtractAndValidateDataFromView(s, ctx, &view, b64ViewContentList)
	if err != nil {
		return "", err
	}
	fmt.Println("Extracted view data successfully")
	// TEST CODE below: uncomment only if you need to debug during testing
	//fmt.Printf("View data: %s\n", string(viewData))

	return string(viewData), nil
}

// WriteExternalState flow is used to process a response from a foreign network for state.
// 1. Verify Proofs that are returned
// 2. Call application chaincode
func (s *SmartContract) WriteExternalState(ctx contractapi.TransactionContextInterface, applicationID string, applicationChannel string, applicationFunction string, applicationArgs []string, argIndicesForSubstitution []int, addresses []string, b64ViewProtos []string, b64ViewContents [][]string) error {
	funcStartTime := time.Now()
	if len(argIndicesForSubstitution) != len(addresses) {
		return logThenErrorf("Number of argument indices for substitution (%d) does not match number of addresses (%d)", len(argIndicesForSubstitution), len(addresses))
	}
	if len(addresses) != len(b64ViewProtos) {
		return logThenErrorf("Number of addresses (%d) does not match number of views (%d)", len(addresses), len(b64ViewProtos))
	}
	if len(addresses) != len(b64ViewContents) {
		return logThenErrorf("Number of addresses (%d) does not match number of view contents (%d)", len(addresses), len(b64ViewContents))
	}

	arr := append([]string{applicationFunction}, applicationArgs...)

	// 1. Verify proofs that are returned
	for i, argIndex := range argIndicesForSubstitution {

		// TEST CODE - logging encoded view data for use in unit tests
		/*fmt.Printf("VIEW for arg %d: %s\n", i, b64ViewProtos[i])
		for j := range len(b64ViewContents[i]) {
			fmt.Printf("VIEW CONTENTS for arg %d, index %d: %s\n", i, j, b64ViewContents[i][j])
		}*/

		// Validate argument index
		if argIndex >= len(applicationArgs) {
			return logThenErrorf("Index %d out of bounds of array (length %d)", argIndex, len(applicationArgs))
		}
		// Validate proof and extract view data
		viewData, err := s.ParseAndValidateView(ctx, addresses[i], b64ViewProtos[i], b64ViewContents[i])
		if err != nil {
			return err
		}
		// Substitute argument in list with view data
		arr[argIndex + 1] = viewData        // First argument is the CC function name
	}

	// 2. Call application chaincode with created state as the argument
	byteArgs := strArrToBytesArr(arr)
	log.Info(fmt.Sprintf("Calling invoke chaincode. AppId: %s, appChannel: %s", applicationID, applicationChannel))
	pbResp := ctx.GetStub().InvokeChaincode(applicationID, byteArgs, applicationChannel)
	if pbResp.Status != shim.OK {
		return logThenErrorf("Application chaincode invoke error: %s", string(pbResp.GetMessage()))
	}
	funcExecutionTime := time.Since(funcStartTime)
	fmt.Printf("WRITE_EXTERNAL_STATE: %+v\n", funcExecutionTime)
	return nil
}

// VerifyView takes a view that is returned from an external network and verifies
// that it is valid according to the proof type used for the particular protocol.
//
// It first determines from the protocol and proof type in the View's metadata how the
// verification should be done and then calls the appropriate verification function.
func (s *SmartContract) VerifyView(ctx contractapi.TransactionContextInterface, b64ViewProto string, address string) error {
	viewB64Bytes, err := base64.StdEncoding.DecodeString(b64ViewProto)
	if err != nil {
		return logThenErrorf("Unable to base64 decode data: %s", err.Error())
	}
	var view common.View
	err = protoV2.Unmarshal(viewB64Bytes, &view)
	if err != nil {
		return logThenErrorf("View Unmarshal error: %s", err)
	}
	addressStruct, err := parseAddress(address)
	if err != nil {
		return logThenErrorf("Unable to parse address: %s", err.Error())
	}
	// Find the verification policy for the network and view.
	verificationPolicy, err := resolvePolicy(s, ctx, addressStruct.LedgerSegment, addressStruct.ViewSegment)
	if err != nil {
		return logThenErrorf("Unable to resolve verification policy: %s", err.Error())
	}
	switch view.Meta.Protocol {
	case common.Meta_CORDA:
		switch view.Meta.ProofType {
		case "Notarization":
			return verifyCordaNotarization(s, ctx, view.Data, verificationPolicy, addressStruct.LedgerSegment, address)
		default:
			return logThenErrorf("Proof type not supported: %s", view.Meta.ProofType)
		}
	case common.Meta_FABRIC:
		switch view.Meta.ProofType {
		case "Notarization":
			return verifyFabricNotarization(
				s,
				ctx,
				view.Data,
				verificationPolicy,
				addressStruct.LedgerSegment,
				address)
		default:
			return logThenErrorf("Proof type not supported: %s", view.Meta.ProofType)
		}
	default:
		return logThenErrorf("Verification Error: Unrecognised protocol %s", view.Meta.Protocol)
	}

	// TODO: Somewhere, we need to validate the requestor certificate and the nonce within the InteropPayload
}

// The verifyCordaNotarization function is used to verify views that come from a Corda network
// that were generated with Notarization proofs.
//
// Verification requires the following steps:
// 1. Create [CordaViewData] from the view.
// 2. Verify address in payload is the same as original address
// 3. Verify each of the signatures in the Notarization array according to the data bytes and certificate.
// 4. Check the certificates are valid according to the Membership.
// 5. Check the notarizations fulfill the verification policy of the request.
func verifyCordaNotarization(s *SmartContract, ctx contractapi.TransactionContextInterface, data []byte, verificationPolicy *common.Policy, securityDomain, address string) error {
	// Create CordaViewData from the seralized view data
	var cordaViewData corda.ViewData
	err := protoV2.Unmarshal(data, &cordaViewData)
	if err != nil {
		return logThenErrorf("Unable to decode corda view data: %s", err.Error())
	}

	signerList := []string{}
	var viewPayload []byte
	for i, value := range cordaViewData.NotarizedPayloads {
		x509Cert, err := parseCert(value.Certificate)
		if err != nil {
			return logThenErrorf("Unable to parse certificate: %s", err.Error())
		}
		if i == 0 {
			viewPayload = value.Payload
		}
		// 2. Verify address in each proposal response payload is the same as original address
		var interopPayload common.InteropPayload
		err = protoV2.Unmarshal(value.Payload, &interopPayload)
		if err != nil {
			return logThenErrorf("Unable to decode corda view data: %s", err.Error())
		}
		if address != interopPayload.Address {
			return logThenErrorf("Address in response does not match original address: Original: %s Response: %s", address, interopPayload.Address)
		}
		// 3. Verify each of the signatures in the Notarization array according to the data bytes and certificate.
		decodedSignature, err := base64.StdEncoding.DecodeString(value.Signature)
		if err != nil {
			return logThenErrorf("Corda signature could not be decoded from base64: %s", err.Error())
		}
		err = validateSignature(string(value.Payload), x509Cert, string(decodedSignature))
		if err != nil {
			return logThenErrorf("Unable to Validate Signature: %s", err.Error())
		}
		signerList = append(signerList, value.Id)
		// 4. Check the certificates are valid according to the Membership.
		err = verifyMemberInSecurityDomain(s, ctx, value.Certificate, securityDomain, value.Id)
		if err != nil {
			return logThenErrorf("Verify membership failed. Certificate not valid: %s", err.Error())
		}
	}

	// 5. Check the notarizations fulfill the verification policy of the request.
	requiredSigners := verificationPolicy.Criteria
	for _, signer := range requiredSigners {
		if !Contains(signerList, signer) {
			return logThenErrorf("Notarizations missing signer: %s", signer)
		}
	}
	log.Infof("Proof associated with response '%s' from Corda network for query '%s' is VALID", string(viewPayload), address)
	return nil
}

// The verifyFabricNotarization function is used to verify views that come from a Fabric network
// that were generated with Notarization proofs.
//
// Verification requires the following checks to be performed:
// 1. Ensure the response is in a valid format - view data should be parsed to [FabricViewData] and the
// list of responses in the [FabricViewData] should be parsed to proposal reponses.
// 2. Verify address in each proposal response payload is the same as original address
// 3. Verify each of the endorser signatures in the ProposalResponse according to the response payload and certificate.
// 4. Check each of the endorser certificates matches the member's entry in the network's Membership.
// 5. Check that the notarizations fulfill the verification policy of the request.
func verifyFabricNotarization(s *SmartContract, ctx contractapi.TransactionContextInterface, data []byte, verificationPolicy *common.Policy, securityDomain string, address string) error {
	// 1. Ensure the response is in a valid format
	var fabricViewData fabric.FabricView
	err := protoV2.Unmarshal(data, &fabricViewData)
	if err != nil {
		return logThenErrorf("Unable to decode fabric view data: %s", err.Error())
	}
	signerList := []string{}
	var viewPayload []byte
	for i, endorsedProposalResponse := range fabricViewData.EndorsedProposalResponses {
		// 2. Verify address in each proposal response payload is the same as original address
		var chaincodeAction peer.ChaincodeAction
		err = proto.Unmarshal(endorsedProposalResponse.Payload.Extension, &chaincodeAction)
		if err != nil {
			return logThenErrorf("Unable to Unmarshal ChaincodeAction: %s", err.Error())
		}
		if i == 0 {
			viewPayload = chaincodeAction.Response.Payload
		}
		var interopPayload common.InteropPayload
		err = protoV2.Unmarshal(chaincodeAction.Response.Payload, &interopPayload)
		if err != nil {
			return logThenErrorf("Unable to Unmarshal interopPayload: %s", err.Error())
		}
		if address != interopPayload.Address {
			return logThenErrorf("Address in response does not match original address: Original: %s Response: %s", address, interopPayload.Address)
		}

		var serialisedIdentity msp.SerializedIdentity
		err := proto.Unmarshal(endorsedProposalResponse.Endorsement.Endorser, &serialisedIdentity)
		x509Cert, err := parseCert(string(serialisedIdentity.IdBytes))
		if err != nil {
			return logThenErrorf("Unable to parse certificate: %s", err.Error())
		}
		proposalResponsePayloadBytes, err := proto.Marshal(endorsedProposalResponse.Payload)
		if err != nil {
			return logThenErrorf("Unable to marshal proposal response payload: %s", err.Error())
		}

		// 3. Verify each of the endorser signatures in the ProposalResponse according to the response payload and certificate.
		err = validateSignature(string(append(proposalResponsePayloadBytes, endorsedProposalResponse.Endorsement.Endorser...)), x509Cert, string(endorsedProposalResponse.Endorsement.Signature))
		if err != nil {
			return logThenErrorf("Unable to Validate Signature: %s", err.Error())
		}

		// 4. Check each of the endorser certificates matches the member's entry in the network's Membership.
		org := serialisedIdentity.Mspid
		err = verifyMemberInSecurityDomain(s, ctx, string(serialisedIdentity.IdBytes), securityDomain, org)
		if err != nil {
			return logThenErrorf("Verify membership failed. Certificate not valid: %s", err.Error())
		}
		signerList = append(signerList, org)
	}
	// 5. Check the notarizations fulfill the verification policy of the request.
	requiredSigners := verificationPolicy.Criteria
	for _, signer := range requiredSigners {
		if !Contains(signerList, signer) {
			return logThenErrorf("Notarizations missing signer: %s", signer)
		}
	}
	log.Infof("Proof associated with response '%s' from Fabric network for query '%s' is VALID", string(viewPayload), address)
	return nil
}
