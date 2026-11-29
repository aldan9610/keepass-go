// Local entropy estimate mirroring the Go implementation for instant UI feedback.
export function estimateEntropyLocal(pw: string): number {
  if (!pw) return 0
  let classes = 0
  if (/[a-z]/.test(pw)) classes += 26
  if (/[A-Z]/.test(pw)) classes += 26
  if (/[0-9]/.test(pw)) classes += 10
  if (/[^a-zA-Z0-9]/.test(pw)) classes += 32
  if (classes === 0) classes = 1
  const bitsPerChar = Math.log2(classes)
  return Math.min(256, Math.round(bitsPerChar * pw.length))
}

export function strengthClass(bits: number): string {
  if (bits < 40) return 'strength-bad'
  if (bits < 65) return 'strength-poor'
  if (bits < 100) return 'strength-weak'
  if (bits < 128) return 'strength-good'
  return 'strength-excellent'
}
