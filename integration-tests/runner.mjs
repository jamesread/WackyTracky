import * as process from 'node:process'
import waitOn from 'wait-on'
import { spawn } from 'node:child_process'
import net from 'node:net'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(__dirname, '..')
const serviceDir = path.join(repoRoot, 'service')
const frontendDir = path.join(repoRoot, 'frontend')
const migrationsDir = path.join(repoRoot, 'database', 'sqlite', 'migrations')
const binaryPath = path.join(serviceDir, 'wacky-tracky-server')
const configTemplate = path.join(__dirname, 'configs', 'default', 'config.yaml')

export default function getRunner () {
  return new WackyTrackyTestRunner()
}

// Ask the OS for a free port so the suite never collides with another local
// service on a well-known port such as 8080.
function findFreePort () {
  return new Promise((resolve, reject) => {
    const srv = net.createServer()
    srv.unref()
    srv.on('error', reject)
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address()
      srv.close(() => resolve(port))
    })
  })
}

function run (cmd, args, cwd) {
  return new Promise((resolve, reject) => {
    const child = spawn(cmd, args, { cwd, stdio: 'inherit', shell: cmd === 'npm' })
    child.on('close', (code) => (code === 0 ? resolve() : reject(new Error(`${cmd} ${args.join(' ')} exited ${code}`))))
  })
}

/**
 * A throwaway server directory: <tmp>/run is the server's working directory
 * (config.yaml and data live there) and <tmp>/frontend links to the built UI,
 * which the server finds at ../frontend/dist. Every start() gets a fresh one,
 * so test files never share tasks, lists or users, and the developer's own
 * service/config.yaml is never touched.
 */
function makeServerDir () {
  const base = fs.mkdtempSync(path.join(os.tmpdir(), 'wacky-tracky-it-'))
  const runDir = path.join(base, 'run')
  fs.mkdirSync(path.join(runDir, 'data', 'todotxt'), { recursive: true })
  fs.symlinkSync(frontendDir, path.join(base, 'frontend'), 'dir')
  fs.copyFileSync(configTemplate, path.join(runDir, 'config.yaml'))
  return runDir
}

class WackyTrackyTestRunner {
  BASE_URL = null
  serverProcess = null
  auth = false

  baseUrl () {
    return this.BASE_URL
  }

  /** Build the frontend and service once for the whole suite (global setup). */
  async build () {
    console.log('      Building frontend...')
    await run('npm', ['run', 'build'], frontendDir)
    console.log('      Building service...')
    await run('make', ['build'], serviceDir)
  }

  /**
   * Start a server with an empty database.
   *
   * auth: false (default) runs with WACKYTRACKY_DEV_DISABLE_AUTH, an anonymous
   * superuser, for task-UI tests. auth: true needs a real login; a fresh
   * database bootstraps the default admin/admin account.
   */
  async start ({ auth = false } = {}) {
    if (!fs.existsSync(binaryPath)) {
      throw new Error('Service binary not found at ' + binaryPath)
    }
    const runDir = makeServerDir()
    const port = process.env.WT_TEST_PORT || await findFreePort()
    this.BASE_URL = `http://localhost:${port}/`
    this.auth = auth

    console.log(`      Starting WackyTracky server on port ${port} (auth ${auth ? 'on' : 'off'})...`)
    const env = {
      ...process.env,
      PORT: String(port),
      WACKYTRACKY_MIGRATIONS_DIR: migrationsDir,
      WACKYTRACKY_SECURE_COOKIES: 'false'
    }
    if (auth) {
      delete env.WACKYTRACKY_DEV_DISABLE_AUTH
    } else {
      env.WACKYTRACKY_DEV_DISABLE_AUTH = 'true'
    }
    this.serverProcess = spawn(binaryPath, [], { cwd: runDir, env })

    this.serverProcess.stdout?.on('data', (d) => process.env.CI === 'true' && process.stdout.write(d))
    this.serverProcess.stderr?.on('data', (d) => process.env.CI === 'true' && process.stderr.write(d))
    this.serverProcess.on('close', (code) => {
      if (code != null) console.log('      Server exited with code', code)
    })

    await waitOn({ resources: [this.BASE_URL], timeout: 15000 })
    console.log('      Server started and reachable')
  }

  async stop () {
    if (!this.serverProcess) return
    if (this.serverProcess.exitCode != null) {
      console.log('      Server already exited')
      return
    }
    this.serverProcess.kill()
    console.log('      Server killed')
    await new Promise((resolve) => setTimeout(resolve, process.env.CI === 'true' ? 2000 : 300))
  }
}
