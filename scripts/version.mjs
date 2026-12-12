import { readFile, writeFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import path from 'node:path'

const root = fileURLToPath(new URL('../', import.meta.url))
const read = (file) => readFile(path.join(root, file), 'utf8')
const packageFile = 'frontend/package.json'
const packageSource = await read(packageFile)
const pkg = JSON.parse(packageSource)
const current = pkg.version
const argument = process.argv[2]
const check = argument === '--check'
const pattern = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/
if (!pattern.test(current)) throw new Error('Package version must use MAJOR.MINOR.PATCH')

let next = current
if (['major', 'minor', 'patch'].includes(argument)) {
  const parts = current.split('.').map(Number)
  const position = ['major', 'minor', 'patch'].indexOf(argument)
  parts[position]++
  for (let index = position + 1; index < parts.length; index++) parts[index] = 0
  next = parts.join('.')
} else if (!check && pattern.test(argument ?? '')) {
  next = argument
} else if (!check) {
  throw new Error('Usage: node scripts/version.mjs patch|minor|major|X.Y.Z|--check')
}
const parts = next.split('.').map(Number)
if (parts.some((part) => !Number.isSafeInteger(part) || part > 65535)) {
  throw new Error('Version components must fit native four-part Windows version fields')
}
if (!check) {
  const previous = current.split('.').map(Number)
  const difference = parts.findIndex((part, index) => part !== previous[index])
  if (difference < 0 || parts[difference] < previous[difference]) throw new Error('The next version must increase')
}

const pending = new Map()
const originals = new Map()
async function update(file, replacements) {
  const source = await read(file)
  let result = source
  for (const [expression, value] of replacements) {
    if (!expression.test(result)) throw new Error('Version field missing in ' + file)
    expression.lastIndex = 0
    result = result.replace(expression, (_match, prefix, _version, suffix) => prefix + value + suffix)
  }
  if (check && result !== source) throw new Error('Version mismatch in ' + file + ', expected ' + next)
  originals.set(file, source)
  pending.set(file, result)
}

const native = next + '.0'
await update(packageFile, [[/("version":\s*")([^"]+)(")/, next]])
await update('frontend/package-lock.json', [[/("version":\s*")([^"]+)(")/, next]])
const lockSource = pending.get('frontend/package-lock.json')
const lock = JSON.parse(lockSource)
if (!lock.packages?.['']) throw new Error('Root package missing from package-lock.json')
if (check && lock.packages[''].version !== next) throw new Error('Root lockfile package version mismatch')
lock.packages[''].version = next
pending.set('frontend/package-lock.json', JSON.stringify(lock, null, 2) + '\n')

await update('build/config.yml', [
  [/^(  version: ")([^"]+)(")/m, next],
  [/^(#   version: ")([^"]+)(")/m, next],
])
await update('build/windows/info.json', [
  [/("file_version":\s*")([^"]+)(")/, next],
  [/("ProductVersion":\s*")([^"]+)(")/, next],
])
await update('build/windows/wails.exe.manifest', [[/(<assemblyIdentity\b[^>]*\bversion=")([^"]+)(")/, native]])
for (const file of ['build/windows/msix/template.xml', 'build/windows/msix/app_manifest.xml']) {
  await update(file, [[/(\bVersion=")([^"]+)(")/, native]])
}
await update('build/windows/nsis/wails_tools.nsh', [[/(!define INFO_PRODUCTVERSION ")([^"]+)(")/, next]])
await update('build/windows/nsis/project.nsi', [[/^(!define INFO_PRODUCTVERSION ")([^"]+)("\r?)$/m, next]])
for (const file of ['build/darwin/Info.plist', 'build/darwin/Info.dev.plist', 'build/ios/Info.plist']) {
  await update(file, [[/(<key>CFBundle(?:ShortVersionString|Version)<\/key>\s*<string>)([^<]+)(<\/string>)/g, next]])
}
await update('build/ios/Info.dev.plist', [
  [/(<key>CFBundleShortVersionString<\/key>\s*<string>)([^<]+)(<\/string>)/, next + '-dev'],
  [/(<key>CFBundleVersion<\/key>\s*<string>)([^<]+)(<\/string>)/, next],
])
await update('build/linux/nfpm/nfpm.yaml', [[/^(version: ")([^"]+)(")/m, next]])
await update('build/android/app/build.gradle', [[/(versionName ")([^"]+)(")/, next]])
if (!check) {
  const file = 'build/android/app/build.gradle'
  const source = pending.get(file)
  pending.set(file, source.replace(/(versionCode\s+)(\d+)/, (_match, prefix, code) => {
    const value = Number(code) + 1
    if (value > 2100000000) throw new Error('Android versionCode limit reached')
    return prefix + value
  }))
}

if (check) {
  console.log('Version ' + next + ' is synchronized')
} else {
  try {
    for (const [file, contents] of pending) await writeFile(path.join(root, file), contents)
  } catch (error) {
    await Promise.allSettled([...originals].map(([file, contents]) => writeFile(path.join(root, file), contents)))
    throw error
  }
  console.log('Rune Toolbox ' + current + ' -> ' + next)
}
