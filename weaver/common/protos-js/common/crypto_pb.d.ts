// package: common.crypto
// file: common/crypto.proto

/* tslint:disable */
/* eslint-disable */

import * as jspb from "google-protobuf";

export class DBEKey extends jspb.Message { 
    getSrs(): Uint8Array | string;
    getSrs_asU8(): Uint8Array;
    getSrs_asB64(): string;
    setSrs(value: Uint8Array | string): DBEKey;
    getVersion(): number;
    setVersion(value: number): DBEKey;

    serializeBinary(): Uint8Array;
    toObject(includeInstance?: boolean): DBEKey.AsObject;
    static toObject(includeInstance: boolean, msg: DBEKey): DBEKey.AsObject;
    static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
    static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
    static serializeBinaryToWriter(message: DBEKey, writer: jspb.BinaryWriter): void;
    static deserializeBinary(bytes: Uint8Array): DBEKey;
    static deserializeBinaryFromReader(message: DBEKey, reader: jspb.BinaryReader): DBEKey;
}

export namespace DBEKey {
    export type AsObject = {
        srs: Uint8Array | string,
        version: number,
    }
}

export class EncryptionInfo extends jspb.Message { 
    getMechanism(): EncryptionMechanism;
    setMechanism(value: EncryptionMechanism): EncryptionInfo;
    getKey(): Uint8Array | string;
    getKey_asU8(): Uint8Array;
    getKey_asB64(): string;
    setKey(value: Uint8Array | string): EncryptionInfo;

    serializeBinary(): Uint8Array;
    toObject(includeInstance?: boolean): EncryptionInfo.AsObject;
    static toObject(includeInstance: boolean, msg: EncryptionInfo): EncryptionInfo.AsObject;
    static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
    static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
    static serializeBinaryToWriter(message: EncryptionInfo, writer: jspb.BinaryWriter): void;
    static deserializeBinary(bytes: Uint8Array): EncryptionInfo;
    static deserializeBinaryFromReader(message: EncryptionInfo, reader: jspb.BinaryReader): EncryptionInfo;
}

export namespace EncryptionInfo {
    export type AsObject = {
        mechanism: EncryptionMechanism,
        key: Uint8Array | string,
    }
}

export enum EncryptionMechanism {
    ECIES = 0,
    DBE = 1,
}
