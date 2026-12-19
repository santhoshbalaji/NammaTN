#!/usr/bin/env node
// OpenAPI → typed clients generator for NammaTN.
//
// Reads backend/api/openapi.json (the single contract source of truth, already
// enforced by the Go route-vs-spec drift test) and emits, for each client:
//   • typed MODELS from components.schemas
//   • ENDPOINT path/method constants from paths (keyed by operationId)
//
// The hand-written networking shells (web authInterceptor, iOS APIClient actor,
// Android OkHttp ApiClient) are kept; they are fed these generated models +
// path constants so a renamed/removed endpoint becomes a compile error in every
// client. Run via `npm run api:gen`. CI re-runs it and `git diff --exit-code`s
// the outputs, so changing the spec without regenerating fails the build.
//
// No external dependencies — Node stdlib only.

import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..')
const SPEC = resolve(ROOT, 'backend/api/openapi.json')
const HEADER_NOTE = 'DO NOT EDIT — generated from backend/api/openapi.json by scripts/openapi-codegen/generate.mjs. Run `npm run api:gen`.'

const spec = JSON.parse(readFileSync(SPEC, 'utf8'))
const schemas = spec.components?.schemas ?? {}

// A Sendable JSON-value type for schema-less / additionalProperties fields
// (JSONB attributes, dynamic category fields). Emitted inside `enum API`.
const SWIFT_ANY_CODABLE = `    /// A type-erased, Sendable JSON value for schema-less fields (JSONB attributes).
    enum AnyCodableValue: Codable, Sendable {
        case string(String), int(Int), double(Double), bool(Bool)
        case array([AnyCodableValue]), object([String: AnyCodableValue]), null

        init(from decoder: Decoder) throws {
            let c = try decoder.singleValueContainer()
            if c.decodeNil() { self = .null }
            else if let v = try? c.decode(Bool.self) { self = .bool(v) }
            else if let v = try? c.decode(Int.self) { self = .int(v) }
            else if let v = try? c.decode(Double.self) { self = .double(v) }
            else if let v = try? c.decode(String.self) { self = .string(v) }
            else if let v = try? c.decode([AnyCodableValue].self) { self = .array(v) }
            else if let v = try? c.decode([String: AnyCodableValue].self) { self = .object(v) }
            else { self = .null }
        }

        func encode(to encoder: Encoder) throws {
            var c = encoder.singleValueContainer()
            switch self {
            case .null: try c.encodeNil()
            case .bool(let v): try c.encode(v)
            case .int(let v): try c.encode(v)
            case .double(let v): try c.encode(v)
            case .string(let v): try c.encode(v)
            case .array(let v): try c.encode(v)
            case .object(let v): try c.encode(v)
            }
        }
    }

`

// ── schema helpers ───────────────────────────────────────────────────────────

const refName = (ref) => ref.split('/').pop()

// Collect {props, required} for an object schema, flattening allOf (merging each
// branch's properties and unioning required).
function collectObject(schema) {
  const props = {}
  const required = new Set(schema.required ?? [])
  if (Array.isArray(schema.allOf)) {
    for (const branch of schema.allOf) {
      const b = branch.$ref ? schemas[refName(branch.$ref)] : branch
      if (!b) continue
      const sub = collectObject(b)
      Object.assign(props, sub.props)
      for (const r of sub.required) required.add(r)
    }
  }
  Object.assign(props, schema.properties ?? {})
  return { props, required }
}

// Models are object-shaped top-level schemas. (Pure enum/scalar aliases are
// inlined at use sites rather than emitted as named types.)
function isModel(schema) {
  return schema.type === 'object' || schema.properties || schema.allOf
}

// A property is optional unless it is in the required set; nullable widens too.
// A map whose additionalProperties are nullable gets nullable values.
const isOptional = (name, prop, requiredSet) => !requiredSet.has(name) || prop.nullable === true

// ── per-language type mappers ────────────────────────────────────────────────

function tsType(s) {
  if (!s) return 'unknown'
  if (s.$ref) return refName(s.$ref)
  if (s.allOf) return 'Record<string, unknown>'
  switch (s.type) {
    case 'string': return 'string'
    case 'integer':
    case 'number': return 'number'
    case 'boolean': return 'boolean'
    case 'array': return `${tsType(s.items)}[]`
    case 'object':
      if (s.additionalProperties && s.additionalProperties !== true)
        return `Record<string, ${tsType(s.additionalProperties)}${s.additionalProperties.nullable === true ? ' | null' : ''}>`
      return 'Record<string, unknown>'
    default: return 'unknown'
  }
}

function swiftType(s) {
  if (!s) return 'AnyCodableValue'
  if (s.$ref) return refName(s.$ref)
  if (s.allOf) return '[String: AnyCodableValue]'
  switch (s.type) {
    case 'string': return 'String'
    case 'integer': return 'Int'
    case 'number': return 'Double'
    case 'boolean': return 'Bool'
    case 'array': return `[${swiftType(s.items)}]`
    case 'object':
      if (s.additionalProperties && s.additionalProperties !== true)
        return `[String: ${swiftType(s.additionalProperties)}${s.additionalProperties.nullable === true ? '?' : ''}]`
      return '[String: AnyCodableValue]'
    default: return 'AnyCodableValue'
  }
}

function kotlinType(s) {
  if (!s) return 'JsonElement'
  if (s.$ref) return refName(s.$ref)
  if (s.allOf) return 'Map<String, JsonElement>'
  switch (s.type) {
    case 'string': return 'String'
    case 'integer': return 'Int'
    case 'number': return 'Double'
    case 'boolean': return 'Boolean'
    case 'array': return `List<${kotlinType(s.items)}>`
    case 'object':
      if (s.additionalProperties && s.additionalProperties !== true)
        return `Map<String, ${kotlinType(s.additionalProperties)}${s.additionalProperties.nullable === true ? '?' : ''}>`
      return 'Map<String, JsonElement>'
    default: return 'JsonElement'
  }
}

const enumDoc = (prop) => (Array.isArray(prop.enum) ? ` (one of: ${prop.enum.join(', ')})` : '')

// OpenAPI property names are wire names and cannot be renamed just because a
// client language reserves one of them (for example, the JSON field `public`).
// Swift and Kotlin both support backtick-escaped identifiers, and their Codable
// / kotlinx.serialization implementations retain the original JSON key.
const SWIFT_KEYWORDS = new Set([
  'associatedtype', 'class', 'deinit', 'enum', 'extension', 'fileprivate',
  'func', 'import', 'init', 'inout', 'internal', 'let', 'open', 'operator',
  'private', 'precedencegroup', 'protocol', 'public', 'rethrows', 'static',
  'struct', 'subscript', 'typealias', 'var', 'break', 'case', 'catch',
  'continue', 'default', 'defer', 'do', 'else', 'fallthrough', 'for', 'guard',
  'if', 'in', 'repeat', 'return', 'throw', 'switch', 'where', 'while', 'as',
  'Any', 'false', 'is', 'nil', 'self', 'Self', 'super', 'throws', 'true', 'try'
])

const KOTLIN_KEYWORDS = new Set([
  'as', 'break', 'class', 'continue', 'do', 'else', 'false', 'for', 'fun',
  'if', 'in', 'interface', 'is', 'null', 'object', 'package', 'return',
  'super', 'this', 'throw', 'true', 'try', 'typealias', 'typeof', 'val',
  'var', 'when', 'while', 'by', 'catch', 'constructor', 'delegate', 'dynamic',
  'field', 'file', 'finally', 'get', 'import', 'init', 'param', 'property',
  'receiver', 'set', 'setparam', 'where', 'actual', 'abstract', 'annotation',
  'companion', 'const', 'crossinline', 'data', 'enum', 'expect', 'external',
  'final', 'infix', 'inline', 'inner', 'internal', 'lateinit', 'noinline',
  'open', 'operator', 'out', 'override', 'private', 'protected', 'public',
  'reified', 'sealed', 'suspend', 'tailrec', 'vararg'
])

const escapedIdentifier = (name, keywords) => keywords.has(name) ? `\`${name}\`` : name
const swiftIdentifier = (name) => escapedIdentifier(name, SWIFT_KEYWORDS)
const kotlinIdentifier = (name) => escapedIdentifier(name, KOTLIN_KEYWORDS)

// ── endpoints ────────────────────────────────────────────────────────────────

const HTTP_METHODS = new Set(['get', 'post', 'put', 'patch', 'delete'])
const API_PREFIX = '/api/v1'

// safeId turns an operationId into a valid identifier for all three languages
// (camelCasing across any non-alphanumeric run, e.g. "getSitemap.xml" →
// "getSitemapXml"), and prefixes a digit-leading id with "op".
function safeId(id) {
  let s = id.replace(/[^A-Za-z0-9]+([A-Za-z0-9])?/g, (_, c) => (c ? c.toUpperCase() : ''))
  if (/^[0-9]/.test(s)) s = 'op' + s
  return s
}

// Endpoints, keyed by (sanitized) operationId, with the path made relative to
// /api/v1 (the clients' base URL already includes that prefix).
function endpoints() {
  const out = []
  const seen = new Map()
  for (const [path, methods] of Object.entries(spec.paths ?? {})) {
    for (const [method, op] of Object.entries(methods)) {
      if (!HTTP_METHODS.has(method) || !op?.operationId) continue
      const rel = path.startsWith(API_PREFIX) ? path.slice(API_PREFIX.length) || '/' : path
      const id = safeId(op.operationId)
      if (seen.has(id)) throw new Error(`endpoint id collision after sanitizing: ${id} (${op.operationId} vs ${seen.get(id)})`)
      seen.set(id, op.operationId)
      out.push({ id, method: method.toUpperCase(), path: rel })
    }
  }
  out.sort((a, b) => a.id.localeCompare(b.id))
  return out
}

const sortedModels = Object.entries(schemas)
  .filter(([, s]) => isModel(s))
  .sort(([a], [b]) => a.localeCompare(b))

// ── TypeScript ───────────────────────────────────────────────────────────────

function genTS() {
  let m = `// ${HEADER_NOTE}\n/* eslint-disable */\n\n`
  for (const [name, schema] of sortedModels) {
    const { props, required } = collectObject(schema)
    m += `export interface ${name} {\n`
    for (const [pname, prop] of Object.entries(props)) {
      const opt = isOptional(pname, prop, required)
      const nullable = prop.nullable === true ? ' | null' : ''
      m += `  ${pname}${opt ? '?' : ''}: ${tsType(prop)}${nullable};${enumDoc(prop) ? ` //${enumDoc(prop)}` : ''}\n`
    }
    m += `}\n\n`
  }

  let e = `// ${HEADER_NOTE}\n/* eslint-disable */\n\n`
  e += `export const Endpoints = {\n`
  for (const ep of endpoints()) {
    e += `  ${ep.id}: { method: '${ep.method}', path: '${ep.path}' },\n`
  }
  e += `} as const;\n\n`
  e += `export type EndpointId = keyof typeof Endpoints;\n\n`
  e += `/** Substitute {param} placeholders in an endpoint path. */\n`
  e += `export function apiPath(id: EndpointId, params: Record<string, string | number> = {}): string {\n`
  e += `  let p: string = Endpoints[id].path;\n`
  e += `  for (const [k, v] of Object.entries(params)) p = p.replace(\`{\${k}}\`, encodeURIComponent(String(v)));\n`
  e += `  return p;\n`
  e += `}\n`

  write('src/app/core/api/generated/models.ts', m)
  write('src/app/core/api/generated/endpoints.ts', e)
}

// ── Swift ────────────────────────────────────────────────────────────────────

function genSwift() {
  // Models are namespaced under `enum API` so generated `API.Issue` etc. never
  // collide with the app's hand-written `struct Issue` (same module).
  let m = `// ${HEADER_NOTE}\nimport Foundation\n\n`
  m += `enum API {\n`
  m += SWIFT_ANY_CODABLE
  for (const [name, schema] of sortedModels) {
    const { props, required } = collectObject(schema)
    m += `    struct ${name}: Codable, Sendable {\n`
    for (const [pname, prop] of Object.entries(props)) {
      const opt = isOptional(pname, prop, required)
      m += `        var ${swiftIdentifier(pname)}: ${swiftType(prop)}${opt ? '?' : ''}${enumDoc(prop) ? `  //${enumDoc(prop)}` : ''}\n`
    }
    m += `    }\n\n`
  }
  m += `}\n`

  let e = `// ${HEADER_NOTE}\nimport Foundation\n\n`
  e += `enum APIEndpoints {\n`
  for (const ep of endpoints()) {
    e += `    static let ${ep.id} = (method: "${ep.method}", path: "${ep.path}")\n`
  }
  e += `\n    /// Substitute {param} placeholders in an endpoint path.\n`
  e += `    static func path(_ template: String, _ params: [String: CustomStringConvertible] = [:]) -> String {\n`
  e += `        var p = template\n`
  e += `        for (k, v) in params { p = p.replacingOccurrences(of: "{\\(k)}", with: "\\(v)") }\n`
  e += `        return p\n`
  e += `    }\n`
  e += `}\n`

  write('ios-native/NammaTN/Generated/APIModels.swift', m)
  write('ios-native/NammaTN/Generated/APIEndpoints.swift', e)
}

// ── Kotlin ───────────────────────────────────────────────────────────────────

function genKotlin() {
  const pkg = 'app.nammatn.data.generated'
  let m = `// ${HEADER_NOTE}\npackage ${pkg}\n\nimport kotlinx.serialization.Serializable\nimport kotlinx.serialization.json.JsonElement\n\n`
  for (const [name, schema] of sortedModels) {
    const { props, required } = collectObject(schema)
    const entries = Object.entries(props)
    m += `@Serializable\ndata class ${name}(\n`
    entries.forEach(([pname, prop], i) => {
      const opt = isOptional(pname, prop, required)
      const type = kotlinType(prop) + (opt ? '?' : '')
      const def = opt ? ' = null' : ''
      const comma = i < entries.length - 1 ? ',' : ''
      m += `    val ${kotlinIdentifier(pname)}: ${type}${def}${comma}${enumDoc(prop) ? `  //${enumDoc(prop)}` : ''}\n`
    })
    m += `)\n\n`
  }

  let e = `// ${HEADER_NOTE}\npackage ${pkg}\n\n`
  e += `data class ApiEndpoint(val method: String, val path: String)\n\n`
  e += `object ApiEndpoints {\n`
  for (const ep of endpoints()) {
    e += `    val ${ep.id} = ApiEndpoint("${ep.method}", "${ep.path}")\n`
  }
  e += `\n    /** Substitute {param} placeholders in an endpoint path. */\n`
  e += `    fun path(template: String, params: Map<String, Any> = emptyMap()): String {\n`
  e += `        var p = template\n`
  e += `        for ((k, v) in params) p = p.replace("{$k}", v.toString())\n`
  e += `        return p\n`
  e += `    }\n`
  e += `}\n`

  write('android-native/app/src/main/java/app/nammatn/data/generated/ApiModels.kt', m)
  write('android-native/app/src/main/java/app/nammatn/data/generated/ApiEndpoints.kt', e)
}

// ── io ───────────────────────────────────────────────────────────────────────

function write(rel, contents) {
  const abs = resolve(ROOT, rel)
  mkdirSync(dirname(abs), { recursive: true })
  writeFileSync(abs, contents)
  console.log('wrote', rel)
}

genTS()
genSwift()
genKotlin()
console.log(`\ngenerated ${sortedModels.length} models + ${endpoints().length} endpoints for 3 clients`)
