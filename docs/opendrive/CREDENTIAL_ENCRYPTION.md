# Connected-account credential encryption

Opendrive's credential envelope uses AES-256-GCM from Go's standard library.

## Key provisioning

Generate a cryptographically random 32-byte key outside the application and store it in a deployment secret manager or protected environment configuration. Encode the raw key with standard Base64. Decode it with `opendrive.ParseCredentialKey`, then construct a `CredentialCipher` with `opendrive.NewCredentialCipher`.

Never commit the key, place it in the database, include it in API responses, or write it to logs. Back it up securely: losing it makes stored provider credentials unrecoverable. Rotating it requires decrypting and re-encrypting every credential with a controlled migration.

## Envelope

The stored string is `odc1:` followed by Base64(nonce || AES-GCM ciphertext-and-tag). Every encryption uses a fresh random nonce. The fixed associated data binds the ciphertext to Opendrive's storage-credential purpose. Unknown versions, malformed envelopes, wrong keys, and authentication failures are rejected.

## Integration boundary

The DB model continues to accept opaque ciphertext; callers must encrypt before persistence and decrypt only inside trusted server-side provider adapters. Do not expose decrypted values or ciphertext through account APIs. The encryption helper does not provision keys, perform OAuth, rotate keys, or automatically encrypt existing records. Existing records must not be treated as encrypted unless they carry a valid supported envelope.
