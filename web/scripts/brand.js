// Copies the original logos to public/brand. The copies are never edited.
import { cpSync, mkdirSync } from 'node:fs'

const root = new URL('../../logo/', import.meta.url)
const out = new URL('../public/brand/', import.meta.url)
mkdirSync(out, { recursive: true })
cpSync(root, out, { recursive: true })
