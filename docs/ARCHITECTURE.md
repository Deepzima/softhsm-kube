# softhsm-kube Architecture

## Overview

```
┌────────────────────────────────────────────────────-─┐
│                    Clients                           |
│                                                      │
│  Bank-Vaults    vault-k8s-kms    cert-manager   App  │
���  (unseal)       (etcd encrypt)   (PKI sign)        │
└───────┬──────────────┬──────────────┬────────────┬───┘
        │              │              │            │
        └──────────────┴──────┬───────┴────────────┘
                              │ gRPC :5696
                              │ (PKCS#11 operations)
                    ┌─────────┴──────────┐
                    │  softhsm-kube pod  │
                    │                    │
                    │  ┌──────────────┐  │
                    │  │ gRPC server  │  │
                    │  │  (Go)        │  │
                    │  └��─────┬──────┘  │
                    │         │ CGO      │
                    │  ┌─────���┴─────┐. │
                    │  │ SoftHSM2     │  │
                    │  │ (PKCS#11)    │  │
                    │  └──────┬───────┘  │
                    │         │          │
                    │  ┌──────┴───────┐  │
                    │  │ Token Store  │  │
                    │  │ (PV)         │  │
                    │  └──────────────┘  │
                    └────────────────────┘
```

## Components

### gRPC Server (Go)

The server exposes a subset of PKCS#11 operations via gRPC:

```protobuf
service HSM {
  // Key management
  rpc GenerateKey(GenerateKeyRequest) returns (GenerateKeyResponse);
  rpc DestroyKey(DestroyKeyRequest) returns (DestroyKeyResponse);
  rpc ListKeys(ListKeysRequest) returns (ListKeysResponse);

  // Crypto operations
  rpc Encrypt(EncryptRequest) returns (EncryptResponse);
  rpc Decrypt(DecryptRequest) returns (DecryptResponse);
  rpc Sign(SignRequest) returns (SignResponse);
  rpc Verify(VerifyRequest) returns (VerifyResponse);
  rpc WrapKey(WrapKeyRequest) returns (WrapKeyResponse);
  rpc UnwrapKey(UnwrapKeyRequest) returns (UnwrapKeyResponse);

  // Health
  rpc Health(HealthRequest) returns (HealthResponse);
}
```

Key principle: **keys never leave the HSM**. Clients send data to encrypt/sign, receive the result. The private key material stays in the SoftHSM token store.

### SoftHSM2

OASIS PKCS#11 implementation in software. Stores keys in encrypted token files on disk. The gRPC server interacts via CGO bindings to `libsofthsm2.so`.

### Token Store (PV)

Persistent Volume for SoftHSM token data. Keys survive pod restarts. StatefulSet ensures stable storage identity.

## Security Model

```
Trust boundary
─────────────────────────────────────────
  Client pod         │  softhsm-kube pod
                     │
  "encrypt this"  ──>│──> SoftHSM2 encrypts
  "<ciphertext>" <──│<── returns ciphertext
                     │
  NEVER:             │
  "give me the key" ──X── DENIED
─────────────────────────────────────────
```

- **Keys never exported** — PKCS#11 `CKA_EXTRACTABLE=false` by default
- **gRPC over mTLS** (optional, via Envoy sidecar) — only authenticated clients can call operations
- **Pod security** — `restricted` PSA, read-only rootfs, non-root, no capabilities
- **Audit** — gRPC interceptor logs every operation (key ID, operation, timestamp, caller)

## Production Swap

```
Dev/Staging:  App → gRPC → softhsm-kube pod (SoftHSM2)
Production:   App → gRPC → pkcs11-proxy → Thales Luna Network HSM
              App → gRPC → AWS CloudHSM (via pkcs11 provider)
```

Same gRPC interface. Change the Service endpoint or use a PKCS#11 proxy that speaks to real hardware.
