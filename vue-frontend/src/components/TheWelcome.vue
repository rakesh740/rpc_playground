<script lang="ts">
import WelcomeItem from './WelcomeItem.vue'
import DocumentationIcon from './icons/IconDocumentation.vue'
import ToolingIcon from './icons/IconTooling.vue'
import EcosystemIcon from './icons/IconEcosystem.vue'
import CommunityIcon from './icons/IconCommunity.vue'
import SupportIcon from './icons/IconSupport.vue'
import { LudoClient } from '../lib/connect'

export default {
  data() {
    return {
      names: ['Emil, Hans', 'Mustermann, Max', 'Tisch, Roman'],
      selected: '',
      prefix: '',
      first: '',
      last: '',
      name:'',
      greetingResponse: '',
      users: [
        { id: 1, first: 'Ada', last: 'Lovelace' },
        { id: 2, first: 'Alan', last: 'Turing' }
      ],
      editingId: 0
    }
  },
  computed: {
    filteredNames() {
      return this.names.filter((n) =>
        n.toLowerCase().startsWith(this.prefix.toLowerCase())
      )
    },
    isEditing() {
      return this.editingId !== 0;
    }
  },
  watch: {
    
  },
  methods: {
    create() {
      if (this.hasValidInput()) {
        const fullName = `${this.last}, ${this.first}`
        if (!this.names.includes(fullName)) {
          this.names.push(fullName)
          this.first = this.last = ''
        }
      }
    },
    del() {
      if (this.selected) {
        const i = this.names.indexOf(this.selected)
        this.names.splice(i, 1)
        this.selected = this.first = this.last = ''
      }
    },
    hasValidInput() {
      return this.first.trim() && this.last.trim()
    },
    async fetchGreeting(user: {first: string, last: string, id: number}) {
      try {
        const response = await LudoClient.greet({
          name: user.first + ' ' + user.last
        })
        this.greetingResponse = response.greeting
        console.log("this.greeting response ", this.greetingResponse)
      } catch (error) {
        console.error('Error calling Greet:', error)
        this.greetingResponse = 'Error: ' + (error as Error).message
      }
    },
    saveUser() {
      if (!this.first || !this.last) {
        alert("Both fields are required!");
        return;
      }

      if (this.isEditing) {
        // UPDATE: Find by ID and replace
        const index = this.users.findIndex(u => u.id === this.editingId);
        this.users[index] = { 
          id: this.editingId, 
          first: this.first, 
          last: this.last 
        };
      } else {
        // CREATE: Add new object with unique ID
        this.users.push({
          id: Date.now(),
          first: this.first,
          last: this.last
        });
      }
      this.resetForm();
    },
    editUser(user: {first: string, last: string, id: number}) {
      this.first = user.first;
      this.last = user.last;
      this.editingId = user.id;
    },
    deleteUser(id: number) {
      this.users = this.users.filter(user => user.id !== id);
      if (this.editingId === id) this.resetForm();
    },

    resetForm() {
      this.first = '';
      this.last = '';
      this.editingId = 0;
    },
    openReadmeInEditor () {() => fetch('/__open-in-editor?file=README.md')}
  },
  // mounted() {
  //   this.fetchGreeting()
  // },
  components: {
    WelcomeItem,
    DocumentationIcon,
    ToolingIcon,
    EcosystemIcon,
    CommunityIcon,
    SupportIcon,
  }
}
</script>

<template allign="center">
  <!-- <WelcomeItem>
    <template #icon>
      <DocumentationIcon />
    </template>
    <template #heading>Documentation</template>

    Vue’s
    <a href="https://vuejs.org/" target="_blank" rel="noopener">official documentation</a>
    provides you with all information you need to get started.
  </WelcomeItem> -->


  <div class="crud-container">
    <h2>User Management</h2>
    
    <div class="form-box">
      <label>Name: <input v-model="first" placeholder="First Name"></label>
      <label color="black">Surname: <input v-model="last" placeholder="Last Name"></label>
      
      <div class="button-group">
        <button @click="saveUser" :class="{ 'update-btn': isEditing }">
          {{ isEditing ? 'Update User' : 'Add User' }}
        </button>
        <button v-if="isEditing" @click="resetForm" class="cancel-btn">Cancel</button>
      </div>
    </div>

    <hr />

    <ul class="user-list">
      <li v-for="user in users" :key="user.id">
        <span><strong>{{ user.first }}</strong> {{ user.last }}</span>
        <div class="actions">
          <button @click="editUser(user)" class="edit-btn">Edit</button>
          <button @click="deleteUser(user.id)" class="delete-btn">Delete</button>
          <button @click="fetchGreeting(user)">Greet</button>
          <p>{{ greetingResponse }} </p>
        </div>
      </li>
    </ul>

    <p v-if="users.length === 0">List is empty.</p>
  </div>
</template>


<style scoped>
.crud-container { max-width: 400px; margin: 2rem auto; font-family: sans-serif; }
.form-box { display: flex; flex-direction: column; gap: 1rem; background: #f9f9f9; padding: 1rem; border-radius: 8px; }
.button-group { display: flex; gap: 10px; }
.user-list { padding: 0; list-style: none; }
.user-list li { 
  display: flex; 
  justify-content: space-between; 
  padding: 10px; 
  border-bottom: 1px solid #eee; 
}
.update-btn { background-color: #4caf50; color: white; border: none; padding: 8px; cursor: pointer; }
.delete-btn { color: #ff4444; border: none; background: none; cursor: pointer; }
.edit-btn { color: #2196f3; border: none; background: none; cursor: pointer; }
</style>