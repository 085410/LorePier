export const CLI_EXECUTABLE = 'lorepier'
export const CLI_PROFILE = 'lorepier'

/** A deployment may publish installers at a same-origin path or on a release host. */
export function resolveCliDownloadUrl(encoded: string | undefined, origin: string): string {
  if (!encoded) return ''
  try {
    const value = new TextDecoder('utf-8', { fatal: true })
      .decode(Uint8Array.from(atob(encoded), char => char.charCodeAt(0))).trim()
    if (!value) return ''
    const url = new URL(value, origin && origin !== 'null' ? origin : undefined)
    return (url.protocol === 'https:' || url.protocol === 'http:') && !url.username && !url.password
      ? url.href
      : ''
  } catch {
    return ''
  }
}

/** The CLI appends /api/v1 itself; retain any reverse-proxy path prefix. */
export function buildCLIConnectCommand(apiBaseUrl: string, origin: string): string {
  let host = 'https://your-server.com'
  try {
    const url = new URL(apiBaseUrl, origin && origin !== 'null' ? origin : undefined)
    if (url.protocol === 'https:' || url.protocol === 'http:') {
      const path = url.pathname.replace(/\/+$/, '').replace(/\/api\/v1$/, '')
      host = `${url.origin}${path}`
    }
  } catch {
    // Desktop bindings can still be loading when the page first renders.
  }
  // POSIX shell quoting prevents URL characters from becoming shell syntax.
  const quotedHost = `'${host.replace(/'/g, `'"'"'`)}'`
  return `${CLI_EXECUTABLE} profile add ${CLI_PROFILE} --host ${quotedHost} --use &&\n${CLI_EXECUTABLE} auth login`
}
