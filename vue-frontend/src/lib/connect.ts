import { createConnectTransport } from '@connectrpc/connect-web'
import { createClient } from '@connectrpc/connect'
import { LudoService } from '../gen/ludo/v1/ludo_pb'

export const transport = createConnectTransport({
  baseUrl: 'http://localhost:8080',
})

export const LudoClient = createClient(LudoService, transport)
