# Changelog

The CamBill SDKs share one version. Releases before 0.15.0 are in the [Node SDK's changelog](https://github.com/cubetiqlabs/cambill-sdk-node/blob/main/CHANGELOG.md).

## 0.16.0

- New webhook `invoice.payment_mismatch`: a payment arrived that the invoice could not take, such as an installment paid twice (refund it); `EventInvoicePaymentMismatch`, with `InvoicePaymentMismatchData`.

## 0.15.1

- No changes to the SDK's code. This is the first version published automatically from its GitHub repository.

## 0.15.0

- **Reissue.** `PaymentIntentInput.Reissue` creates a new payment with the `ExternalID` of an expired one. Without it the API now answers `409 Payment Expired` instead of returning the expired payment.
- `PaymentIntent.Reused` and `Warning` say when a create returned a payment that already had the `ExternalID`.
