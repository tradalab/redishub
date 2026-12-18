import { describe, it, expect, vi, beforeEach } from "vitest"

let currentStream: any = null
const execMock = vi.fn()

function makeMockStream() {
  const buffer: any[] = []
  const waiters: ((r: IteratorResult<any>) => void)[] = []
  const rejecters: ((e: unknown) => void)[] = []
  let done = false
  let failure: unknown
  const stream: any = {
    cancelled: false,
    push(frame: any) {
      if (done) return
      if (waiters.length) {
        rejecters.shift()
        waiters.shift()!({ value: frame, done: false })
      } else buffer.push(frame)
    },
    fail(err: unknown) {
      done = true
      failure = err
      waiters.length = 0
      while (rejecters.length) rejecters.shift()!(err)
    },
    finish() {
      done = true
      rejecters.length = 0
      while (waiters.length) waiters.shift()!({ value: undefined, done: true })
    },
    cancel: vi.fn(() => {
      stream.cancelled = true
      done = true
      rejecters.length = 0
      while (waiters.length) waiters.shift()!({ value: undefined, done: true })
    }),
    [Symbol.asyncIterator]() {
      return {
        next: (): Promise<IteratorResult<any>> => {
          if (buffer.length) return Promise.resolve({ value: buffer.shift(), done: false })
          if (failure) return Promise.reject(failure)
          if (done) return Promise.resolve({ value: undefined, done: true })
          return new Promise((res, rej) => {
            waiters.push(res)
            rejecters.push(rej)
          })
        },
      }
    },
  }
  return stream
}

vi.mock("@/api", () => ({
  console: {
    exec: (...args: any[]) => {
      execMock(...args)
      currentStream = makeMockStream()
      return currentStream
    },
  },
}))

import { CommandEngine } from "./engine"
import { CommandContext } from "./types"

function ctx(raw: string, id = "id-1", connectionId = "c1"): CommandContext {
  return { id, raw, parsed: { name: raw.split(" ")[0], args: [] }, connectionId, databaseIdx: 0 }
}

beforeEach(() => {
  execMock.mockClear()
  currentStream = null
})

describe("CommandEngine", () => {
  it("execs the command and resolves with the streamed stdout", async () => {
    const engine = new CommandEngine()
    const p = engine.execute(ctx("PING", "req-1"))
    await Promise.resolve()

    expect(execMock).toHaveBeenCalledOnce()
    expect(execMock.mock.calls[0][0].command).toBe("PING")

    currentStream.push({ stdout: "PONG" })
    currentStream.finish()
    const res = await p
    expect(res.status).toBe("success")
    expect(res.stdout).toBe("PONG")
    expect(res.executionTimeMs).toBeGreaterThanOrEqual(0)
  })

  it("sends the console session so MULTI and the commands after it share one Redis connection", async () => {
    const engine = new CommandEngine()
    const p = engine.execute({ ...ctx("MULTI", "req-tx"), session: "tab-1" })
    await Promise.resolve()

    expect(execMock.mock.calls[0][0].session).toBe("tab-1")
    currentStream.push({ stdout: "OK" })
    currentStream.finish()
    await p
  })

  it("reports the database the server fell back to when the console session ended", async () => {
    const engine = new CommandEngine()
    const p = engine.execute({ ...ctx("GET", "req-ended"), session: "tab-1" })
    await Promise.resolve()

    currentStream.push({ stdout: "v", session_ended: true, database_index: 2 })
    currentStream.finish()
    const res = await p
    expect(res.status).toBe("success")
    expect(res.sessionEndedOnDb).toBe(2)

    const q = engine.execute({ ...ctx("GET", "req-live"), session: "tab-1" })
    await Promise.resolve()
    currentStream.push({ stdout: "v", session_ended: false, database_index: 0 })
    currentStream.finish()
    expect((await q).sessionEndedOnDb).toBeUndefined()
  })

  it("maps stderr output to an error status", async () => {
    const engine = new CommandEngine()
    const p = engine.execute(ctx("BADCMD", "req-err"))
    await Promise.resolve()

    currentStream.push({ stderr: "ERR unknown command" })
    currentStream.finish()
    const res = await p
    expect(res.status).toBe("error")
    expect(res.stderr).toMatch(/unknown command/)
  })

  it("keeps the server error so the console can tell a step-up from a denial", async () => {
    const engine = new CommandEngine()
    const p = engine.execute(ctx("FLUSHDB", "req-step"))
    await Promise.resolve()

    const err = Object.assign(new Error("sign in again"), { code: "step_up_required", details: { max_age: 300 } })
    currentStream.fail(err)
    const res = await p
    expect(res.status).toBe("error")
    expect(res.stderr).toBe("sign in again")
    expect(res.error).toBe(err)
  })

  it("runs middleware in order and short-circuits without exec", async () => {
    const engine = new CommandEngine()
    const order: string[] = []
    engine.use(async (_c, next) => {
      order.push("a")
      return next()
    })
    engine.use(async c => {
      order.push("b")
      return { id: c.id, status: "error", stderr: "blocked", executionTimeMs: 0 }
    })
    engine.use(async (_c, next) => {
      order.push("c")
      return next()
    })

    const res = await engine.execute(ctx("FLUSHALL", "req-mw"))
    expect(order).toEqual(["a", "b"])
    expect(res.status).toBe("error")
    expect(execMock).not.toHaveBeenCalled()
  })

  it("cancels via AbortSignal: cancels the stream and resolves cancelled", async () => {
    const engine = new CommandEngine()
    const ac = new AbortController()
    const c = ctx("BLPOP q 0", "req-cancel")
    c.signal = ac.signal
    const p = engine.execute(c)
    await Promise.resolve()

    ac.abort()
    const res = await p
    expect(res.status).toBe("cancelled")
    expect(currentStream.cancel).toHaveBeenCalledOnce()
  })
})
