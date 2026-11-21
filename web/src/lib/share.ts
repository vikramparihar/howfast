export function buildSharePayload(mbps: number, pingMs: number | null): { text: string; url: string } {
  const url = typeof window !== "undefined" ? window.location.href.split("#")[0] : "";
  const speed = mbps < 10 ? mbps.toFixed(1) : Math.round(mbps).toString();
  let text = `My internet download speed is ${speed} Mbps`;
  if (pingMs != null) {
    text += ` (${pingMs} ms latency)`;
  }
  text += ". Test yours:";
  return { text, url };
}

export function shareTwitter(mbps: number, pingMs: number | null): string {
  const { text, url } = buildSharePayload(mbps, pingMs);
  const params = new URLSearchParams({ text: `${text} ${url}` });
  return `https://twitter.com/intent/tweet?${params}`;
}

export function shareFacebook(mbps: number, pingMs: number | null): string {
  const { url } = buildSharePayload(mbps, pingMs);
  const q = new URLSearchParams({ u: url, quote: buildSharePayload(mbps, pingMs).text });
  return `https://www.facebook.com/sharer/sharer.php?${q}`;
}

export function shareLinkedIn(mbps: number, pingMs: number | null): string {
  const { url } = buildSharePayload(mbps, pingMs);
  const params = new URLSearchParams({ url });
  return `https://www.linkedin.com/sharing/share-offsite/?${params}`;
}