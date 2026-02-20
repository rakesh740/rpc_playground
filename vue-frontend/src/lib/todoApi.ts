import { createClient } from "@connectrpc/connect";
import { LudoService } from '../gen/ludo/v1/ludo_pb'
import { transport } from "./connect";

const client = createClient(LudoService, transport);

export const LudoClient = {
  async getAll() {
    const res = await client.getAllTasks({});
    console.log(res.tasks)
    return res.tasks;
  },

  async getById(id: string) {
    return client.getTask({ id });
  },

  async create(title: string) {
    return client.createTask({ title });
  },

  async update(id: string, title: string, completed: boolean) {
    return client.updateTask({ id, title, completed });
  },

  async delete(id: string) {
    await client.deleteTask({ id });
    return null;
  },
};
