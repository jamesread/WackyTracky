/**
 * Minimal Connect JSON client for seeding data and checking results from
 * tests, independent of the UI under test.
 */
const SERVICE = 'api/wackytracky.clientapi.v1.WackyTrackyClientService'

export class Api {
  constructor (baseUrl) {
    this.baseUrl = baseUrl
    this.cookie = ''
  }

  async call (method, body = {}) {
    const res = await fetch(`${this.baseUrl}${SERVICE}/${method}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...(this.cookie ? { Cookie: this.cookie } : {}) },
      body: JSON.stringify(body)
    })
    const text = await res.text()
    if (!res.ok) throw new Error(`${method} failed: ${res.status} ${text}`)
    const setCookie = res.headers.getSetCookie?.() ?? []
    if (setCookie.length) this.cookie = setCookie.map((c) => c.split(';')[0]).join('; ')
    return text ? JSON.parse(text) : {}
  }

  /** Log in (auth-enabled servers) and keep the session cookie for later calls. */
  async login (username = 'admin', password = 'admin') {
    const res = await this.call('LoginWithUsernameAndPassword', { username, password })
    if (!res.standardResponse?.success) throw new Error('login failed: ' + JSON.stringify(res))
    return res
  }

  async lists () {
    return (await this.call('GetLists')).lists ?? []
  }

  async listByTitle (title) {
    const list = (await this.lists()).find((l) => l.title === title)
    if (!list) throw new Error(`no list titled ${title}`)
    return list
  }

  /** The default Inbox list (created by the todotxt backend). */
  async inbox () {
    const lists = await this.lists()
    return lists.find((l) => /inbox/i.test(l.title)) ?? lists[0]
  }

  async createList (title) {
    await this.call('CreateList', { title })
    return this.listByTitle(title)
  }

  async createTask (content, { listId, parentTaskId = '' } = {}) {
    const res = await this.call('CreateTask', { content, parentListId: listId, parentTaskId })
    return res.task
  }

  /** Every open task under a list (all depths), with the tree. */
  async listTasks (listId) {
    const res = await this.call('ListTasks', { parentType: 'list', parentId: listId })
    return { tasks: res.tasks ?? [], tree: res.tree ?? {} }
  }

  async taskContents (listId) {
    return (await this.listTasks(listId)).tasks.map((t) => t.content)
  }

  async setNote (taskId, notes) {
    await this.call('SetTaskMetadata', { taskId, field: 'notes', value: notes })
  }

  async notes (taskId) {
    return (await this.call('GetTaskMetadata', { taskId })).fields?.notes ?? ''
  }
}
