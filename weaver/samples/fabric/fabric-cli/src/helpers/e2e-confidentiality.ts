/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

import { EncryptionMechanism } from "@hyperledger-cacti/cacti-weaver-protos-js/common/crypto_pb";

// Description of the '--e2e-confidentiality' option, for command help texts
const e2eConfidentialityOptionDescription =
  "Encryption mechanism for end-to-end confidentiality of the view contents across networks: false (default), ecies (or true), or dbe";

/**
 * Parses the value of the '--e2e-confidentiality' option (case-insensitive):
 * - absent, 'false': no end-to-end confidentiality
 * - 'true' (also when the option is given without a value), 'ecies': ECIES encryption
 * - 'dbe': DBE (distributed broadcast encryption)
 * Throws an error for any other value, so that a mistyped mechanism does not silently fall back to another one.
 */
const parseE2EConfidentiality = (
  value: unknown,
): { confidential: boolean; mechanism: EncryptionMechanism } => {
  if (value === undefined || value === null || value === false) {
    return { confidential: false, mechanism: EncryptionMechanism.ECIES };
  }
  switch (String(value).trim().toLowerCase()) {
    case "false":
      return { confidential: false, mechanism: EncryptionMechanism.ECIES };
    case "true":
    case "ecies":
      return { confidential: true, mechanism: EncryptionMechanism.ECIES };
    case "dbe":
      return { confidential: true, mechanism: EncryptionMechanism.DBE };
    default:
      throw new Error(
        `Invalid value '${value}' for --e2e-confidentiality: must be false, true, ecies or dbe`,
      );
  }
};

export { e2eConfidentialityOptionDescription, parseE2EConfidentiality };
