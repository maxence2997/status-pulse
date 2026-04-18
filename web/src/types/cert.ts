export interface CertDetail {
  server_hostname: string
  ip: string
  port: string
  protocol: string
  cipher_suite: string
  chain: CertChainItem[]
  chain_valid: boolean
  chain_error?: string
  checked_at: string
}

export interface CertChainItem {
  subject: string
  issuer: string
  serial_number: string
  signature_algorithm: string
  public_key_algorithm: string
  public_key_bits: number
  not_before: string
  not_after: string
  dns_names?: string[]
  is_ca: boolean
  is_self_signed: boolean
}
