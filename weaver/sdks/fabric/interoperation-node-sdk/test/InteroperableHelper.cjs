/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

/* eslint-disable no-unused-expressions */

const fs = require("fs");
const keyutil = require("jsrsasign").KEYUTIL;
const sinon = require("sinon");
const chai = require("chai");
const chaiAsPromised = require("chai-as-promised");

chai.use(chaiAsPromised);
const { expect } = chai;
chai.should();

const { Wallets } = require("fabric-network");
const { ContractImpl } = require("fabric-network/lib/contract");
const { NetworkImpl } = require("fabric-network/lib/network");
const { Transaction } = require("fabric-network/lib/transaction");
const ecies = require("../src/eciesCrypto");
const {
  decryptRemoteProposalResponse,
  decryptRemoteChaincodeOutput,
  verifyDecryptedRemoteProposalResponse,
  verifyRemoteProposalResponse,
  getKeyAndCertForRemoteRequestbyUserName,
  getPolicyCriteriaForAddress,
  getSignatoryNodeFromCertificate,
  invokeHandler,
  interopFlow,
  getResponseDataFromView,
} = require("../src/InteroperableHelper");
const {
  deserializeRemoteProposalResponseBase64,
  serializeRemoteProposalResponse,
} = require("../src/decoders");
import { Relay } from "../src/Relay";
import statePb from "@hyperledger-cacti/cacti-weaver-protos-js/common/state_pb";
import cryptoPb from "@hyperledger-cacti/cacti-weaver-protos-js/common/crypto_pb";
import interopPayloadPb from "@hyperledger-cacti/cacti-weaver-protos-js/common/interop_payload_pb";
import fabricViewPb from "@hyperledger-cacti/cacti-weaver-protos-js/fabric/view_data_pb";
import proposalPb from "@hyperledger-cacti/cacti-weaver-protos-js/peer/proposal_pb";
import proposalResponsePb from "@hyperledger-cacti/cacti-weaver-protos-js/peer/proposal_response_pb";

// DBE test artifacts in 'test/data/dbe_view.json', copied from the interop chaincode's test fixture
// 'core/network/fabric-interop-cc/contracts/interop/test_data/fabric_viewdata_dbe_2_orgs.json'
// (from an end-to-end data sharing run with DBE between two 2-org networks):
// - 'view64': a base64 DBE-encrypted view ('confidential_view64' in the fixture)
// - 'address': the address of that view
// - 'dbePublicParams64': the base64 DBE key (SRS and version) returned by the interop chaincode's
//   'GetDbeUpdatePublicParams' function in the requesting network ('dbe_public_params64' in the fixture)
// If the file or a field is missing, the tests fall back to the placeholders built below. As the SDK neither
// decrypts DBE payloads nor interprets the DBE key, the placeholders exercise the same code paths.
const dbeViewFile = `${__dirname}/data/dbe_view.json`;
const loadDBEViewJSON = () =>
  fs.existsSync(dbeViewFile) ? JSON.parse(fs.readFileSync(dbeViewFile).toString()) : {};

// Builds a Fabric view with one proposal response per given interop payload spec
// ({ address, confidential, mechanism (none if undefined), payload })
const buildFabricView = (interopPayloadSpecs) => {
  const fabricView = new fabricViewPb.FabricView();
  for (const spec of interopPayloadSpecs) {
    const interopPayload = new interopPayloadPb.InteropPayload();
    interopPayload.setAddress(spec.address);
    interopPayload.setConfidential(spec.confidential);
    interopPayload.setPayload(spec.payload);
    if (spec.mechanism !== undefined) {
      const encryptionInfo = new cryptoPb.EncryptionInfo();
      encryptionInfo.setMechanism(spec.mechanism);
      interopPayload.setEncryptioninfo(encryptionInfo);
    }
    const response = new proposalResponsePb.Response();
    response.setStatus(200);
    response.setPayload(interopPayload.serializeBinary());
    const chaincodeAction = new proposalPb.ChaincodeAction();
    chaincodeAction.setResponse(response);
    const proposalResponsePayload = new proposalResponsePb.ProposalResponsePayload();
    proposalResponsePayload.setExtension$(chaincodeAction.serializeBinary());
    const endorsedProposalResponse = new fabricViewPb.FabricView.EndorsedProposalResponse();
    endorsedProposalResponse.setPayload(proposalResponsePayload);
    fabricView.addEndorsedProposalResponses(endorsedProposalResponse);
  }
  const meta = new statePb.Meta();
  meta.setProtocol(statePb.Meta.Protocol.FABRIC);
  meta.setProofType("Notarization");
  meta.setSerializationFormat("STRING");
  const view = new statePb.View();
  view.setMeta(meta);
  view.setData(fabricView.serializeBinary());
  return view;
};

// A placeholder DBE ciphertext (a real one can only be decrypted by the requesting network's peers anyway)
const placeholderDBEPayload = () => {
  const dbePayload = new interopPayloadPb.DBEConfidentialPayload();
  dbePayload.setEncryptedPayload(Buffer.from("placeholder-dbe-ciphertext"));
  dbePayload.setTargetsList([1, 2]);
  return dbePayload.serializeBinary();
};

// Base64 DBE key (SRS and version), as returned by the interop chaincode's 'GetDbeUpdatePublicParams'
const loadDBEPublicParamsB64 = () => {
  const { dbePublicParams64 } = loadDBEViewJSON();
  if (dbePublicParams64) {
    return dbePublicParams64;
  }
  // Placeholder if 'dbePublicParams64' is missing from 'test/data/dbe_view.json'
  const dbeKey = new cryptoPb.DBEKey();
  dbeKey.setSrs(Buffer.from("placeholder-srs"));
  dbeKey.setVersion(2);
  return Buffer.from(dbeKey.serializeBinary()).toString("base64");
};

// A DBE-encrypted view with its address
const loadDBEView = () => {
  const dbeViewJSON = loadDBEViewJSON();
  if (dbeViewJSON.view64) {
    return {
      view: statePb.View.deserializeBinary(
        Buffer.from(dbeViewJSON.view64, "base64"),
      ),
      address: dbeViewJSON.address,
    };
  }
  // Placeholder if 'view64' is missing from 'test/data/dbe_view.json'
  const address = "localhost:9083/network2/mychannel:simplestate:Read:Arcturus";
  const dbeSpec = {
    address,
    confidential: true,
    mechanism: cryptoPb.EncryptionMechanism.DBE,
    payload: placeholderDBEPayload(),
  };
  return { view: buildFabricView([dbeSpec, dbeSpec]), address };
};

describe("InteroperableHelper", () => {
  const mspId = "mspId";
  const foreignNetworkId = "foreignNetworkId";
  const userName = "user_name";
  const localRelayEndpoint = "localhost:9081";
  const viewAddresses = [
    "localhost:9080/network1/mychannel:simplestate:Read:Arcturus",
    "localhost:9080/network1/mychannel:simplestate:Read:Betelguese:1",
  ];
  const wrongViewAddress =
    "localhost:9080/network1/mychannel:simplestate:ReadWrong:Arcturus";

  let wallet;
  let interopcc;
  let interopccStub;
  let writeExternalStateTransaction;
  // Initialize wallet with a single user identity
  async function initializeWallet() {
    const privKeyFile = `${__dirname}/data/privKey.pem`;
    const signCertFile = `${__dirname}/data/signCert.pem`;
    const privateKeyStr = fs.readFileSync(privKeyFile).toString();
    const signCert = fs.readFileSync(signCertFile).toString();
    wallet = await Wallets.newInMemoryWallet();
    const userIdentity = {
      credentials: { certificate: signCert, privateKey: privateKeyStr },
      mspId,
      type: "X.509",
    };
    await wallet.put(userName, userIdentity);
    return userIdentity;
  }
  beforeEach(async () => {
    await initializeWallet();
    const network = sinon.createStubInstance(NetworkImpl);
    interopcc = new ContractImpl(network, "interopcc", "InteroperableHelper");
    writeExternalStateTransaction = sinon.createStubInstance(Transaction);
    interopccStub = sinon
      .stub(interopcc, "createTransaction")
      .withArgs("WriteExternalState")
      .returns(writeExternalStateTransaction);
  });

  afterEach(() => {
    sinon.restore();
  });

  describe("deserialize/serialize proposal structures", () => {
    const samplePropJSON = JSON.parse(
      fs.readFileSync(`${__dirname}/data/prop.json`).toString(),
    );
    let deserializedPR;

    it("base64-encoded byte array deserialized into proposal response", () => {
      expect(() => {
        const dpropResp = deserializeRemoteProposalResponseBase64(
          samplePropJSON.resp,
        );
        expect(dpropResp)
          .to.be.an("object")
          .to.include.all.keys("version", "response", "payload", "endorsement");
        expect(dpropResp.response)
          .to.be.an("object")
          .to.include.all.keys("status", "payload");
        expect(dpropResp.endorsement)
          .to.be.an("object")
          .that.has.all.keys("endorser", "signature");
        expect(dpropResp.response.status).to.equal(samplePropJSON.status);
        expect(dpropResp.response.payload).to.be.a("Uint8Array");
        expect(dpropResp.response.payload.toString("utf8")).to.equal(
          samplePropJSON.ccmessage,
        );
        expect(dpropResp.endorsement.endorser).to.be.a("Uint8Array");
        expect(dpropResp.endorsement.signature).to.be.a("Uint8Array");
        deserializedPR = dpropResp;
      }).to.not.throw();
    });

    it("proposal response protobuf serialized into byte string", () => {
      expect(() => {
        const propResp = serializeRemoteProposalResponse(deserializedPR);
        expect(propResp).to.be.a("Uint8Array");
        expect(propResp.toString("base64")).to.equal(samplePropJSON.resp);
      }).to.not.throw();
    });
  });

  describe("cryptographic functions", () => {
    it("encrypt and decrypt a message with default 128-bit AES key", () => {
      const data = '{ "data": "xyz" }';
      const privKeyFile = `${__dirname}/data/privKey.pem`;
      const privKeyPEM = fs.readFileSync(privKeyFile).toString();
      const privKey = keyutil.getKeyFromPlainPrivatePKCS8PEM(privKeyPEM);
      const signCertFile = `${__dirname}/data/signCert.pem`;
      const signCertPEM = fs.readFileSync(signCertFile).toString();
      const pubKey = keyutil.getKey(signCertPEM);
      const cryptoOptions = { hashAlgorithm: "SHA2" };
      expect(() => {
        const encryptedData = ecies.eciesEncryptMessage(
          pubKey,
          Buffer.from(data),
          cryptoOptions,
        );
        expect(encryptedData).to.be.a("Uint8Array");
        expect(() => {
          const decryptedData = ecies.eciesDecryptMessage(
            privKey,
            encryptedData,
            cryptoOptions,
          );
          expect(decryptedData).to.be.a("Uint8Array");
          expect(decryptedData.toString()).to.equal(data);
        }).to.not.throw();
      }).to.not.throw();
    });
  });

  describe("cryptographic functions", () => {
    it("encrypt and decrypt a message with 256-bit AES key", () => {
      const data = '{ "data": "xyz" }';
      const privKeyFile = `${__dirname}/data/privKey.pem`;
      const privKeyPEM = fs.readFileSync(privKeyFile).toString();
      const privKey = keyutil.getKeyFromPlainPrivatePKCS8PEM(privKeyPEM);
      const signCertFile = `${__dirname}/data/signCert.pem`;
      const signCertPEM = fs.readFileSync(signCertFile).toString();
      const pubKey = keyutil.getKey(signCertPEM);
      const cryptoOptions = { hashAlgorithm: "SHA2" };
      expect(() => {
        const encryptedData = ecies.eciesEncryptMessage(
          pubKey,
          Buffer.from(data),
          cryptoOptions,
          32,
        ); // 32 * 8 == 256
        expect(encryptedData).to.be.a("Uint8Array");
        expect(() => {
          const decryptedData = ecies.eciesDecryptMessage(
            privKey,
            encryptedData,
            cryptoOptions,
            32,
          ); // 32 * 8 == 256
          expect(decryptedData).to.be.a("Uint8Array");
          expect(decryptedData.toString()).to.equal(data);
        }).to.not.throw();
      }).to.not.throw();
    });
  });

  describe("decrypt remote proposal response", () => {
    it("decrypt proposal response using private key", () => {
      const samplePropJSON = JSON.parse(
        fs.readFileSync(`${__dirname}/data/prop.json`).toString(),
      );
      const privKeyFile = `${__dirname}/data/privKey.pem`;
      const privKeyPEM = fs.readFileSync(privKeyFile).toString();
      expect(() => {
        const decResp = decryptRemoteProposalResponse(
          samplePropJSON.eresp,
          privKeyPEM,
        );
        expect(decResp)
          .to.be.an("object")
          .to.include.all.keys("version", "response", "payload", "endorsement");
        expect(decResp.response)
          .to.be.an("object")
          .to.include.all.keys("status", "payload");
        expect(decResp.endorsement)
          .to.be.an("object")
          .that.has.all.keys("endorser", "signature");
        expect(decResp.response.status).to.equal(samplePropJSON.status);
        expect(decResp.response.payload).to.be.a("Uint8Array");
        expect(decResp.response.payload.toString("utf8")).to.equal(
          samplePropJSON.ccmessage,
        );
        expect(decResp.payload).to.be.a("Uint8Array");
        expect(decResp.endorsement.endorser).to.be.a("Uint8Array");
        expect(decResp.endorsement.signature).to.be.a("Uint8Array");
      }).to.not.throw();
    });
  });

  describe("decrypt remote chaincode output", () => {
    it("decrypt chaincode output using private key", () => {
      const samplePropJSON = JSON.parse(
        fs.readFileSync(`${__dirname}/data/prop.json`).toString(),
      );
      const privKeyFile = `${__dirname}/data/privKey.pem`;
      const privKeyPEM = fs.readFileSync(privKeyFile).toString();
      expect(() => {
        const decResp = decryptRemoteChaincodeOutput(
          samplePropJSON.eccresp,
          privKeyPEM,
        );
        expect(decResp)
          .to.be.an("object")
          .to.include.all.keys("version", "response", "payload", "endorsement");
        expect(decResp.response)
          .to.be.an("object")
          .to.include.all.keys("status", "payload");
        expect(decResp.response.payload).to.be.a("Uint8Array");
        expect(decResp.response.payload.toString("utf8")).to.equal(
          samplePropJSON.ccmessage,
        );
      }).to.not.throw();
    });
  });

  describe("verify remote proposal response", () => {
    beforeEach(() => {
      const ccResult = fs.readFileSync(
        `${__dirname}/data/exporter_org_msp_config.json`,
      );
      sinon.stub(interopcc, "evaluateTransaction").resolves(ccResult);
    });

    const samplePropJSON = JSON.parse(
      fs.readFileSync(`${__dirname}/data/prop.json`).toString(),
    );
    const privKeyFile = `${__dirname}/data/privKey.pem`;
    const privKeyPEM = fs.readFileSync(privKeyFile).toString();

    it("validate plaintext proposal response and endorsement", async () => {
      const dpropResp = deserializeRemoteProposalResponseBase64(
        samplePropJSON.resp,
      );
      const verificationStatus = await verifyDecryptedRemoteProposalResponse(
        dpropResp,
        foreignNetworkId,
      );
      expect(verificationStatus).to.be.a("boolean");
      expect(verificationStatus).to.be.true;
    });

    it("validate plaintext proposal response and endorsement with wrapper", async () => {
      const verificationStatus = await verifyRemoteProposalResponse(
        samplePropJSON.resp,
        false,
        null,
        foreignNetworkId,
      );
      expect(verificationStatus)
        .to.be.an("object")
        .that.has.all.keys("proposalResponse", "valid");
      expect(verificationStatus.proposalResponse).to.be.a("string");
      expect(verificationStatus.valid).to.be.a("boolean");
      expect(verificationStatus.valid).to.be.true;
    });

    it("validate decrypted proposal response and endorsement", async () => {
      const decResp = decryptRemoteProposalResponse(
        samplePropJSON.eresp,
        privKeyPEM,
      );
      const verificationStatus = await verifyDecryptedRemoteProposalResponse(
        decResp,
        foreignNetworkId,
      );
      expect(verificationStatus).to.be.a("boolean");
      expect(verificationStatus).to.be.true;
    });

    it("validate encrypted proposal response and endorsement with wrapper", async () => {
      const verificationStatus = await verifyRemoteProposalResponse(
        samplePropJSON.eresp,
        true,
        privKeyPEM,
        foreignNetworkId,
      );
      expect(verificationStatus)
        .to.be.an("object")
        .that.has.all.keys("proposalResponse", "valid");
      expect(verificationStatus.proposalResponse).to.be.a("string");
      expect(verificationStatus.valid).to.be.a("boolean");
      expect(verificationStatus.valid).to.be.true;
    });
  });

  describe("get client credentials for remote transaction", () => {
    const privKeyFile = `${__dirname}/data/privKey.pem`;
    const signCertFile = `${__dirname}/data/signCert.pem`;
    const privateKeyStr = fs.readFileSync(privKeyFile).toString();
    const privKey = keyutil.getKeyFromPlainPrivatePKCS8PEM(privateKeyStr);
    const signCert = fs.readFileSync(signCertFile).toString();

    it("obtain key and certificate from wallet identity", async () => {
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      const keyHex = keyutil.getKeyFromPlainPrivatePKCS8PEM(
        keyCert.key.toBytes(),
      ).prvKeyHex;
      expect(keyHex).to.equal(privKey.prvKeyHex);
      expect(keyCert.cert).to.equal(signCert);
    });
  });

  describe("verify get policy criteria lookup", () => {
    beforeEach(() => {
      const vpJSON = {
        securityDomain: "network1",
        identifiers: [
          {
            pattern: "mychannel:simplestate:Read:*",
            policy: { type: "Signature", criteria: ["Org1MSP"] },
          },
          {
            pattern: "notmatching",
            policy: { type: "Signature", criteria: ["NotMatching"] },
          },
        ],
        viewPatterns: [],
      };
      const vpResult = JSON.stringify(vpJSON);
      const interopccStub = sinon
        .stub(interopcc, "evaluateTransaction")
        .resolves(vpResult);
      interopccStub
        .withArgs("GetVerificationPolicyBySecurityDomain", "network1")
        .resolves(vpResult);
      interopccStub
        .withArgs("GetVerificationPolicyBySecurityDomain", "network2")
        .resolves("");
    });

    it("validate policy syntax and attributes", async () => {
      const policyJSON = await getPolicyCriteriaForAddress(
        interopcc,
        viewAddresses[0],
      );
      expect(policyJSON).to.be.an("array");
      expect(policyJSON.length).to.equal(1);
      expect(policyJSON[0]).to.be.equal("Org1MSP");
    });
    it("fail to match verificationPolicy", async () => {
      // no match found
      let policyJSON = await getPolicyCriteriaForAddress(
        interopcc,
        wrongViewAddress,
      );
      expect(policyJSON).to.equal(null);

      // no policy found
      try {
        policyJSON = await getPolicyCriteriaForAddress(
          interopcc,
          wrongViewAddress,
        );
      } catch (error) {
        expect(error.toString()).to.equal(
          "Error: Error during getPolicyCriteriaForAddress: Error: No verification policy for address " +
            wrongViewAddress,
        );
      }
    });
  });

  describe("extract node id from certificate", () => {
    const sampleCordaNodeId = "BuyerBankNode";
    const sampleCertBase64 =
      "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUI0VENDQVgyZ0F3SUJBZ0lJSmJTMHJaRFRkNkF3RkFZSUtvWkl6ajBFQXdJR0NDcUdTTTQ5QXdFSE1EWXhDekFKQmdOVkJBWVRBa2RDTVE4d0RRWURWUVFIREFaTWIyNWtiMjR4RmpBVUJnTlZCQW9NRFVKMWVXVnlRbUZ1YTA1dlpHVXdIaGNOTWpBd01qSTRNREF3TURBd1doY05NamN3TlRJd01EQXdNREF3V2pBMk1Rc3dDUVlEVlFRR0V3SkhRakVQTUEwR0ExVUVCd3dHVEc5dVpHOXVNUll3RkFZRFZRUUtEQTFDZFhsbGNrSmhibXRPYjJSbE1Db3dCUVlESzJWd0F5RUFzZnRabnpSZ3Q4UEIzQlc4Z3FRa05mRHMyUGJLaC9ULytiOVNQM2VadHZpamdaa3dnWll3SFFZRFZSME9CQllFRlAyTWs1NjdyQ0VSYWpXcEZYVFNMVTJEVlhGNE1BOEdBMVVkRXdFQi93UUZNQU1CQWY4d0N3WURWUjBQQkFRREFnS0VNQ01HQTFVZEpRUWNNQm9HQ0NzR0FRVUZCd01CQmdnckJnRUZCUWNEQWdZRVZSMGxBREFmQmdOVkhTTUVHREFXZ0JTcDRiZFpteFhlblptakJ2enJnMDV0b040MHZEQVJCZ29yQmdFRUFZT0tZZ0VCQkFNQ0FRWXdGQVlJS29aSXpqMEVBd0lHQ0NxR1NNNDlBd0VIQTBnQU1FVUNJRjhIbDhSZ1U5T2VLT2NFaVRyYkZSQ0hUVUppN3MyL2wralIwYmFMUnVGN0FpRUF6SGp1Y1loMGNOWHBiUnE2OG0xcDlMaFJRbTBTSkt4ZUFQV2xtRVphKzZNPQotLS0tLUVORCBDRVJUSUZJQ0FURS0tLS0t";

    it("validate remote node name associated with certificate", async () => {
      const nodeId = await getSignatoryNodeFromCertificate(sampleCertBase64);
      expect(nodeId).to.be.a("string");
      expect(nodeId).to.equal(sampleCordaNodeId);
    });
  });
  describe("test invoke handler", () => {
    beforeEach(() => {
      const vpJSON = {
        securityDomain: "network1",
        identifiers: [
          {
            pattern: "mychannel:simplestate:Read",
            policy: { type: "Signature", criteria: ["Org1MSP"] },
          },
          {
            pattern: "notmatching",
            policy: { type: "Signature", criteria: ["NotMatching"] },
          },
        ],
        viewPatterns: [],
      };
      const interopccStub = sinon
        .stub(interopcc, "submitTransaction")
        .resolves(false);
      interopccStub.withArgs("Write", "w", "value").resolves(true);
      interopccStub
        .withArgs(
          "WriteExternalState",
          "interop",
          "mychannel",
          "Write",
          JSON.stringify(["w"], viewAddresses[0]),
        )
        .resolves(true);
      const vpResult = JSON.stringify(vpJSON);
      const interopccStub2 = sinon
        .stub(interopcc, "evaluateTransaction")
        .resolves(vpResult);
      interopccStub2
        .withArgs("GetVerificationPolicyBySecurityDomain", "network1")
        .resolves(vpResult);
    });
    it("works as a normal invoke", async () => {
      const invokeObject = {
        ccArgs: ["w", "value"],
        channel: "MyChannel",
        ccFunc: "Write",
        contractName: "simplestate",
      };
      const remoteJSON = {};
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      const invokeHandlerResponse = await invokeHandler(
        interopcc,
        "networkID",
        "org",
        invokeObject,
        remoteJSON,
        keyCert,
      );
      expect(invokeHandlerResponse).to.be.a("boolean");
      expect(invokeHandlerResponse).to.equal(true);
    });
  });

  describe("get response data from DBE-encrypted view", () => {
    const address = "localhost:9083/network2/mychannel:simplestate:Read:Arcturus";
    const dbeSpec = (specAddress) => ({
      address: specAddress,
      confidential: true,
      mechanism: cryptoPb.EncryptionMechanism.DBE,
      payload: placeholderDBEPayload(),
    });

    it("return view address and flag data as encrypted (it cannot be decrypted by the client)", () => {
      const dbeView = loadDBEView();
      const respData = getResponseDataFromView(dbeView.view);
      expect(respData).to.deep.equal({
        viewAddress: dbeView.address,
        data: null,
        encrypted: true,
      });
    });

    it("fail on mismatching view addresses", () => {
      const view = buildFabricView([dbeSpec(address), dbeSpec(`${address}:2`)]);
      expect(() => getResponseDataFromView(view)).to.throw(
        "Proposal response view addresses mismatch",
      );
    });

    it("fail on mismatching confidentiality flags", () => {
      const plaintextSpec = {
        address,
        confidential: false,
        payload: Buffer.from("plaintext"),
      };
      expect(() =>
        getResponseDataFromView(buildFabricView([dbeSpec(address), plaintextSpec])),
      ).to.throw("Mismatching payload confidentiality flags");
      expect(() =>
        getResponseDataFromView(buildFabricView([plaintextSpec, dbeSpec(address)])),
      ).to.throw("Mismatching payload confidentiality flags");
    });
  });

  describe("test interopFlow", () => {
    const appId = "simplestate";
    const channel = "mychannel";
    const appFn = "Write";
    const appArgs = ["w", "value", "", ""];
    const argsIndices = [2, 3];

    const meta = new statePb.Meta();
    meta.setProtocol(statePb.Meta.Protocol.FABRIC);
    meta.setTimestamp(new Date().toISOString());
    meta.setProofType("Notarization");
    meta.setSerializationFormat("STRING");

    const view1 = new statePb.View();
    view1.setMeta(meta);
    view1.setData(Buffer.from("1"));
    const relayResponse1 = new statePb.RequestState();
    relayResponse1.setRequestId("ABC-123");
    relayResponse1.setStatus(statePb.RequestState.COMPLETED);
    relayResponse1.setView(view1);

    const view2 = new statePb.View();
    view2.setMeta(meta);
    view2.setData(Buffer.from("2"));
    const relayResponse2 = new statePb.RequestState();
    relayResponse2.setRequestId("ABC-124");
    relayResponse2.setStatus(statePb.RequestState.COMPLETED);
    relayResponse2.setView(view2);

    const views64 = [
      Buffer.from(view1.serializeBinary()).toString("base64"),
      Buffer.from(view2.serializeBinary()).toString("base64"),
    ];

    let relayStub;
    const dbePublicParamsB64 = loadDBEPublicParamsB64();

    beforeEach(() => {
      const vpJSON = {
        securityDomain: "network1",
        identifiers: [
          {
            pattern: "mychannel:simplestate:Read:*",
            policy: { type: "Signature", criteria: ["Org1MSP"] },
          },
        ],
        viewPatterns: [],
      };
      writeExternalStateTransaction.submit.resolves(false);
      writeExternalStateTransaction.submit
        .withArgs(
          appId,
          channel,
          appFn,
          JSON.stringify(appArgs),
          JSON.stringify(argsIndices),
          JSON.stringify(viewAddresses),
          JSON.stringify(views64),
          JSON.stringify([[], []]),
        )
        .resolves(true);

      const vpResult = JSON.stringify(vpJSON);
      const interopccStub2 = sinon
        .stub(interopcc, "evaluateTransaction")
        .rejects("interopcc error");
      interopccStub2
        .withArgs("GetVerificationPolicyBySecurityDomain", "network1")
        .resolves(vpResult);
      interopccStub2
        .withArgs("VerifyView", views64[0], viewAddresses[0])
        .resolves(true);
      interopccStub2
        .withArgs("VerifyView", views64[1], viewAddresses[1])
        .resolves(true);
      // Fabric returns transaction results as buffers
      interopccStub2
        .withArgs("GetDbeUpdatePublicParams")
        .resolves(Buffer.from(dbePublicParamsB64));

      //Relay Stub response
      // const relayStub = sinon.stub(relaySDK, "ProcessRequest")
      relayStub = sinon.stub(Relay.prototype, "ProcessRequest");
      relayStub.onCall(1).resolves(relayResponse2);
      relayStub.onCall(2).rejects(new Error("relay error"));
      relayStub.resolves(relayResponse1);
    });

    it("successful data sharing query", async () => {
      const invokeObject = {
        channel: channel,
        ccFunc: appFn,
        ccArgs: appArgs,
        contractName: appId,
      };
      const remoteJSON1 = {
        address: viewAddresses[0],
        Sign: true,
      };
      const remoteJSON2 = {
        ChaincodeFunc: "Read",
        ChaincodeID: "simplestate",
        ChannelID: "mychannel",
        RemoteEndpoint: "localhost:9080",
        NetworkID: "network1",
        Sign: true,
        ccArgs: ["Betelguese", "1"],
      };
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      const interopResponse = await interopFlow(
        interopcc,
        "network-id",
        invokeObject,
        "org",
        localRelayEndpoint,
        argsIndices,
        [remoteJSON1, remoteJSON2],
        keyCert,
      );
      expect(interopResponse)
        .to.be.an("object")
        .that.has.all.keys("views", "result");
      expect(interopResponse.views).to.be.an("array");
      expect(interopResponse.views).to.have.lengthOf(viewAddresses.length);
      expect(interopResponse.views[0]).to.equal(view1);
      expect(interopResponse.views[1]).to.equal(view2);
      expect(interopResponse.result).to.be.a("boolean");
      expect(interopResponse.result).to.equal(true);
    });

    it("fail data sharing query: relay error", async () => {
      const invokeObject = {
        channel: channel,
        ccFunc: appFn,
        ccArgs: appArgs,
        contractName: appId,
      };
      const remoteJSON = {
        address: viewAddresses[0],
        Sign: true,
      };
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      try {
        const interopResponse = await interopFlow(
          interopcc,
          "network-id",
          invokeObject,
          "org",
          localRelayEndpoint,
          [0],
          [remoteJSON],
          keyCert,
        );
      } catch (error) {
        const expectedErrMsg =
          "Error: InteropFlow remote view request error: Error: InteropFlow relay response error: Error: relay error";
        expect(error.toString()).to.equal(expectedErrMsg);
      }
    });

    it("fail data sharing query: view verification error", async () => {
      const invokeObject = {
        channel: channel,
        ccFunc: appFn,
        ccArgs: appArgs,
        contractName: appId,
      };
      const remoteJSON = {
        address: wrongViewAddress,
        Sign: true,
      };
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      try {
        const interopResponse = await interopFlow(
          interopcc,
          "network-id",
          invokeObject,
          "org",
          localRelayEndpoint,
          [0],
          [remoteJSON],
          keyCert,
        );
      } catch (error) {
        const expectedErrMsg =
          "Error: InteropFlow remote view request error: Error: View verification failed Error: Unable to verify view: interopcc error";
        expect(error.toString()).to.equal(expectedErrMsg);
      }
    });

    it("fail data sharing query: write external state error", async () => {
      const invokeObject = {
        channel: channel,
        ccFunc: appFn,
        ccArgs: appArgs,
        contractName: appId,
      };
      const remoteJSON = {
        address: viewAddresses[0],
        Sign: true,
      };
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      const interopResponse = await interopFlow(
        interopcc,
        "network-id",
        invokeObject,
        "org",
        localRelayEndpoint,
        [0],
        [remoteJSON],
        keyCert,
      );
      expect(interopResponse)
        .to.be.an("object")
        .that.has.all.keys("views", "result");
      expect(interopResponse.views).to.be.an("array");
      expect(interopResponse.views).to.have.lengthOf(1);
      expect(interopResponse.views[0]).to.equal(view1);
      expect(interopResponse.result).to.be.a("boolean");
      expect(interopResponse.result).to.equal(false);
    });

    const dbeInvokeObject = {
      channel: channel,
      ccFunc: appFn,
      ccArgs: appArgs,
      contractName: appId,
    };
    const dbeRemoteJSONs = [
      { address: viewAddresses[0], Sign: true },
      { address: viewAddresses[1], Sign: true },
    ];
    // interopFlow with end-to-end confidentiality using DBE
    const dbeInteropFlow = async (gateway = null) => {
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      return interopFlow(
        interopcc,
        "network-id",
        dbeInvokeObject,
        "org",
        localRelayEndpoint,
        argsIndices,
        dbeRemoteJSONs,
        keyCert,
        [],
        false,
        false,
        [],
        true,
        gateway,
        cryptoPb.EncryptionMechanism.DBE,
      );
    };

    it("successful data sharing query with DBE encryption", async () => {
      const interopResponse = await dbeInteropFlow();

      // The DBE key on the ledger is sent with each query, in the base64 form expected by the source network
      expect(
        interopcc.evaluateTransaction.calledWith("GetDbeUpdatePublicParams"),
      ).to.equal(true);
      expect(relayStub.callCount).to.equal(2);
      for (const call of relayStub.getCalls()) {
        const [, , , , , , , confidential, mechanism, key] = call.args;
        expect(confidential).to.equal(true);
        expect(mechanism).to.equal(cryptoPb.EncryptionMechanism.DBE);
        expect(key).to.equal(dbePublicParamsB64);
      }
      // The views are not decrypted by the client: no view contents are submitted (stub resolves true only for these)
      expect(interopResponse.views[0]).to.equal(view1);
      expect(interopResponse.views[1]).to.equal(view2);
      expect(interopResponse.result).to.equal(true);
    });

    it("fail data sharing query with DBE encryption: no DBE key on ledger", async () => {
      interopcc.evaluateTransaction
        .withArgs("GetDbeUpdatePublicParams")
        .resolves(Buffer.from(""));
      await expect(dbeInteropFlow()).to.be.rejectedWith(
        "No DBE Key found on ledger",
      );
      expect(relayStub.callCount).to.equal(0);
    });

    it("fail data sharing query with DBE encryption: DBE key lookup error", async () => {
      interopcc.evaluateTransaction
        .withArgs("GetDbeUpdatePublicParams")
        .rejects(new Error("ledger error"));
      await expect(dbeInteropFlow()).to.be.rejectedWith(
        "Error evaluating transaction GetDbeUpdatePublicParams",
      );
      expect(relayStub.callCount).to.equal(0);
    });

    it("gateway (used to add the application chaincode's endorsement policy) keeps its position in the arguments", async () => {
      // As passed by callers predating the 'encryptionMechanism' argument (e.g., cacti-plugin-copm-fabric)
      const gateway = {
        getNetwork: sinon.stub().resolves(sinon.createStubInstance(NetworkImpl)),
      };
      const keyCert = await getKeyAndCertForRemoteRequestbyUserName(
        wallet,
        userName,
      );
      const interopResponse = await interopFlow(
        interopcc,
        "network-id",
        dbeInvokeObject,
        "org",
        localRelayEndpoint,
        argsIndices,
        dbeRemoteJSONs,
        keyCert,
        [],
        false,
        false,
        [],
        false,
        gateway,
      );
      expect(gateway.getNetwork.calledOnceWith(channel)).to.equal(true);
      expect(interopResponse.result).to.equal(true);
    });
  });
});
