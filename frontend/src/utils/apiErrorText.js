// The server's reason for a failed request, without the "HTTP 400: " prefix
// apiRequest puts in front of it.
export function apiErrorText(error) {
  const msg = error instanceof Error ? error.message : ''
  return msg.replace(/^HTTP \d+:\s*/, '')
}
