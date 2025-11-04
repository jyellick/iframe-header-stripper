/**
 * Cloudflare Worker to proxy DakBoard and strip security headers
 * that prevent iframe embedding in CastDeck
 */

const TARGET_HOST = 'dakboard.com';
const TARGET_ORIGIN = `https://${TARGET_HOST}`;

// Headers to remove or modify (from NotableHeaders in main.go)
const HEADERS_TO_DELETE = [
  'alt-svc',
  'x-frame-options'
];

const HEADERS_TO_SET = {
  'content-security-policy': "frame-ancestors 'self' https://nlcamarillo.github.io/; frame-src 'self' https://accounts.google.com/gsi/ https://www.google.com; connect-src 'self' https://accounts.google.com/gsi",
  'access-control-allow-origin': 'https://nlcamarillo.github.io/',
  'vary': 'Origin'
};

/**
 * Fix cookie SameSite attributes
 * Adds "SameSite=None; Secure" to cookies that don't already have SameSite set
 */
function fixCookieSameSite(cookieHeader) {
  if (!cookieHeader.includes(' SameSite=') && !cookieHeader.includes(' Secure')) {
    return cookieHeader + '; SameSite=None; Secure';
  }
  return cookieHeader;
}

export default {
  async fetch(request, env, ctx) {
    try {
      // Build the proxied URL
      const url = new URL(request.url);
      url.protocol = 'https:';
      url.host = TARGET_HOST;

      // Create a new request with the modified URL
      const modifiedRequest = new Request(url.toString(), {
        method: request.method,
        headers: request.headers,
        body: request.body,
        redirect: 'follow'
      });

      // Fetch from the target
      const response = await fetch(modifiedRequest);

      // Create a new response with modified headers
      const modifiedResponse = new Response(response.body, response);

      // Delete headers that prevent iframe embedding
      for (const header of HEADERS_TO_DELETE) {
        modifiedResponse.headers.delete(header);
      }

      // Set/override specific headers
      for (const [header, value] of Object.entries(HEADERS_TO_SET)) {
        modifiedResponse.headers.set(header, value);
      }

      // Fix cookie SameSite attributes
      const cookies = modifiedResponse.headers.get('set-cookie');
      if (cookies) {
        // Note: set-cookie can have multiple values, but headers.get() returns them concatenated
        // We need to handle this properly by deleting and re-setting
        modifiedResponse.headers.delete('set-cookie');

        // Split on set-cookie boundaries (cookies are separated by ", " in the concatenated string)
        // This is tricky - we need to get all individual cookies
        const cookieArray = response.headers.getSetCookie ? response.headers.getSetCookie() : [cookies];

        for (const cookie of cookieArray) {
          const fixedCookie = fixCookieSameSite(cookie);
          modifiedResponse.headers.append('set-cookie', fixedCookie);
        }
      }

      return modifiedResponse;

    } catch (error) {
      return new Response(`Proxy error: ${error.message}`, {
        status: 500,
        headers: { 'content-type': 'text/plain' }
      });
    }
  }
};
