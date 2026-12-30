/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

import { EncryptionMechanism } from "@hyperledger-cacti/cacti-weaver-protos-js/common/crypto_pb";
import { parseE2EConfidentiality } from "../src/helpers/e2e-confidentiality";

describe("parseE2EConfidentiality", () => {
  test.each([undefined, null, false, "false", "FALSE"])(
    "no end-to-end confidentiality for %p",
    (value) => {
      expect(parseE2EConfidentiality(value)).toEqual({
        confidential: false,
        mechanism: EncryptionMechanism.ECIES,
      });
    },
  );

  // 'true' (boolean) is what the CLI parser yields when the option is given without a value
  test.each([true, "true", "ecies", "ECIES", " ecies "])(
    "ECIES encryption for %p",
    (value) => {
      expect(parseE2EConfidentiality(value)).toEqual({
        confidential: true,
        mechanism: EncryptionMechanism.ECIES,
      });
    },
  );

  test.each(["dbe", "DBE", "Dbe"])("DBE encryption for %p", (value) => {
    expect(parseE2EConfidentiality(value)).toEqual({
      confidential: true,
      mechanism: EncryptionMechanism.DBE,
    });
  });

  // A mistyped mechanism must not silently fall back to another one
  test.each(["", "dbe2", "yes", "rsa", 1])("invalid value %p", (value) => {
    expect(() => parseE2EConfidentiality(value)).toThrow(
      "Invalid value",
    );
  });
});
