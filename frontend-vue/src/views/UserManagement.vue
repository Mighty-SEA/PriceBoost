<template>
  <div class="user-management-container">
    <div class="page-header" style="display: flex; justify-content: space-between; align-items: center;">
      <div>
        <h1 class="page-title">Manajemen Pengguna</h1>
        <p class="page-subtitle">Kelola akun pengguna, peran hak akses (RBAC), dan keamanan platform.</p>
      </div>
      <button class="btn btn-primary" @click="openCreateModal">
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
          <line x1="12" y1="5" x2="12" y2="19"></line>
          <line x1="5" y1="12" x2="19" y2="12"></line>
        </svg>
        Tambah User Baru
      </button>
    </div>

    <!-- Feedback Alerts -->
    <div v-if="alert.show" :class="['alert', alert.type === 'success' ? 'alert-success' : 'alert-danger']" style="margin-bottom: 24px;">
      <svg v-if="alert.type === 'success'" xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <polyline points="20 6 9 17 4 12"></polyline>
      </svg>
      <svg v-else xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="12" cy="12" r="10"></circle>
        <line x1="12" y1="8" x2="12" y2="12"></line>
        <line x1="12" y1="16" x2="12.01" y2="16"></line>
      </svg>
      <span>{{ alert.message }}</span>
    </div>

    <!-- Main Content Card -->
    <UiCard title="Daftar Akun Pengguna">
      <template #header-icon>👥</template>

      <div v-if="loading" style="padding: 40px; text-align: center;">
        <UiSpinner size="large" />
        <p style="color: var(--text-muted); margin-top: 15px;">Memuat data pengguna dari database...</p>
      </div>

      <div v-else-if="users.length === 0" style="padding: 40px; text-align: center; color: var(--text-secondary);">
        <p>Belum ada pengguna terdaftar.</p>
      </div>

      <div v-else class="table-container" style="margin: 0; border: none; background: transparent;">
        <table class="custom-table">
          <thead>
            <tr>
              <th>Username</th>
              <th>Role / Hak Akses</th>
              <th>Tanggal Registrasi</th>
              <th style="text-align: right; padding-right: 24px;">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in users" :key="u.id" :class="{ 'self-row': u.username === currentUsername }">
              <td>
                <div style="display: flex; align-items: center; gap: 8px;">
                  <span style="font-weight: 700; font-size: 14px; color: var(--text-primary);">{{ u.username }}</span>
                  <span v-if="u.username === currentUsername" class="badge-self">Anda</span>
                </div>
              </td>
              <td>
                <UiBadge :type="getRoleBadgeType(u.role)" style="font-size: 10px; font-weight: 700;">
                  {{ formatRole(u.role) }}
                </UiBadge>
              </td>
              <td class="font-mono" style="font-size: 12px; color: var(--text-secondary);">
                {{ formatDate(u.created_at) }}
              </td>
              <td style="text-align: right; padding-right: 24px;">
                <div style="display: flex; justify-content: flex-end; gap: 8px;">
                  <!-- Edit Button: Disabled if Admin tries to edit Super Admin or another Admin -->
                  <button 
                    class="action-icon-btn edit-btn" 
                    :disabled="!canManageTarget(u)"
                    v-tooltip="!canManageTarget(u) ? 'Tidak memiliki izin' : 'Edit User'"
                    @click="openEditModal(u)"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                      <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
                      <path d="M18.5 2.5a2.121 2.121 0 1 1 3 3L12 15l-4 1 1-4Z"></path>
                    </svg>
                  </button>

                  <!-- Delete Button: Disabled for Super Admin, self account, or if Admin tries to delete Admin/Super Admin -->
                  <button 
                    class="action-icon-btn delete-btn" 
                    :disabled="!canDeleteTarget(u)"
                    v-tooltip="!canDeleteTarget(u) ? 'Tidak diizinkan' : 'Hapus User'"
                    @click="confirmDelete(u)"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                      <polyline points="3 6 5 6 21 6"></polyline>
                      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                      <line x1="10" y1="11" x2="10" y2="17"></line>
                      <line x1="14" y1="11" x2="14" y2="17"></line>
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </UiCard>

    <!-- Create / Edit Modal -->
    <UiModal 
      v-if="modal.show" 
      :title="modal.isEdit ? 'Ubah Akun Pengguna' : 'Tambah Pengguna Baru'" 
      @close="closeModal"
    >
      <form @submit.prevent="saveUser" style="display: flex; flex-direction: column; gap: 16px; min-width: 320px;">
        <div class="form-group" style="margin-bottom: 0;">
          <label class="form-label" for="modal-username">Username</label>
          <input
            id="modal-username"
            v-model="modal.form.username"
            type="text"
            class="input-control"
            placeholder="Masukkan username unik"
            required
            :disabled="modal.isEdit && modal.form.username === 'superadmin'"
          />
        </div>

        <div class="form-group" style="margin-bottom: 0;">
          <label class="form-label" for="modal-password">
            Password {{ modal.isEdit ? '(Isi hanya jika ingin diganti)' : '' }}
          </label>
          <input
            id="modal-password"
            v-model="modal.form.password"
            type="password"
            class="input-control"
            placeholder="Masukkan password akun"
            :required="!modal.isEdit"
          />
        </div>

        <div class="form-group" style="margin-bottom: 0;">
          <label class="form-label" for="modal-role">Hak Akses / Peran</label>
          
          <!-- If admin, role selection is restricted to 'user' -->
          <select
            id="modal-role"
            v-model="modal.form.role"
            class="input-control"
            :disabled="!isSuperAdmin || modal.form.role === 'super_admin'"
            required
          >
            <option v-if="modal.form.role === 'super_admin'" value="super_admin">Super Admin</option>
            <option v-if="isSuperAdmin" value="admin">Admin</option>
            <option value="user">User Biasa</option>
          </select>
        </div>

        <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 10px;">
          <button type="button" class="btn btn-secondary" @click="closeModal">Batal</button>
          <button type="submit" :disabled="modal.submitting" class="btn btn-primary">
            <span v-if="modal.submitting" class="spinner-small"></span>
            Simpan Perubahan
          </button>
        </div>
      </form>
    </UiModal>

    <!-- Delete Confirmation Modal -->
    <UiModal v-if="deleteModal.show" title="Konfirmasi Penghapusan" @close="closeDeleteModal">
      <div style="min-width: 320px;">
        <p style="color: var(--text-primary); margin: 0 0 16px 0; font-size: 14px;">
          Apakah Anda yakin ingin menghapus akun pengguna **"{{ deleteModal.user?.username }}"**? Tindakan ini tidak dapat dibatalkan.
        </p>
        <div style="display: flex; justify-content: flex-end; gap: 12px;">
          <button class="btn btn-secondary" @click="closeDeleteModal">Batal</button>
          <button class="btn btn-primary" style="background-color: var(--color-danger);" @click="deleteUser">
            Hapus Permanen
          </button>
        </div>
      </div>
    </UiModal>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'
import { useAuth } from '../composables/useAuth'
import UiCard from '../components/UiCard.vue'
import UiSpinner from '../components/UiSpinner.vue'
import UiBadge from '../components/UiBadge.vue'
import UiModal from '../components/UiModal.vue'

const { username: currentUsername, role: currentRole, isSuperAdmin, API_BASE } = useAuth()

const users = ref([])
const loading = ref(false)

const alert = ref({
  show: false,
  type: 'success',
  message: ''
})

const showAlert = (message, type = 'success') => {
  alert.value.show = true
  alert.value.type = type
  alert.value.message = message
  setTimeout(() => {
    alert.value.show = false
  }, 5000)
}

const fetchUsers = async () => {
  loading.value = true
  try {
    const res = await axios.get(`${API_BASE}/users`)
    users.value = res.data.data || []
  } catch (err) {
    console.error('Failed to fetch users:', err)
    showAlert(err.response?.data?.error || 'Gagal memuat daftar pengguna.', 'danger')
  } finally {
    loading.value = false
  }
}

// Check RBAC permission to edit a user
const canManageTarget = (targetUser) => {
  if (isSuperAdmin.value) {
    return true // Super Admin can edit all
  }
  // Admin can only edit 'user' role
  return targetUser.role === 'user'
}

// Check RBAC permission to delete a user
const canDeleteTarget = (targetUser) => {
  if (targetUser.role === 'super_admin') return false // Super Admin cannot be deleted
  if (targetUser.username === currentUsername.value) return false // Cannot delete self
  
  if (isSuperAdmin.value) {
    return true // Super Admin can delete admins and users
  }
  // Admin can only delete users
  return targetUser.role === 'user'
}

// CRUD Modals Logic
const modal = ref({
  show: false,
  isEdit: false,
  submitting: false,
  user: null,
  form: {
    username: '',
    password: '',
    role: 'user'
  }
})

const openCreateModal = () => {
  modal.value.show = true
  modal.value.isEdit = false
  modal.value.form.username = ''
  modal.value.form.password = ''
  modal.value.form.role = 'user'
}

const openEditModal = (user) => {
  modal.value.show = true
  modal.value.isEdit = true
  modal.value.user = user
  modal.value.form.username = user.username
  modal.value.form.password = ''
  modal.value.form.role = user.role
}

const closeModal = () => {
  modal.value.show = false
}

const saveUser = async () => {
  modal.value.submitting = true
  try {
    if (modal.value.isEdit) {
      // Update User
      await axios.put(`${API_BASE}/users/${modal.value.user.id}`, {
        username: modal.value.form.username,
        password: modal.value.form.password || undefined,
        role: modal.value.form.role
      })
      showAlert(`Akun "${modal.value.form.username}" berhasil diperbarui.`)
    } else {
      // Create User
      await axios.post(`${API_BASE}/users`, {
        username: modal.value.form.username,
        password: modal.value.form.password,
        role: modal.value.form.role
      })
      showAlert(`Akun "${modal.value.form.username}" berhasil didaftarkan.`)
    }
    closeModal()
    fetchUsers()
  } catch (err) {
    console.error('Failed to save user:', err)
    showAlert(err.response?.data?.error || 'Gagal menyimpan data pengguna.', 'danger')
  } finally {
    modal.value.submitting = false
  }
}

// Delete Logic
const deleteModal = ref({
  show: false,
  user: null
})

const confirmDelete = (user) => {
  deleteModal.value.show = true
  deleteModal.value.user = user
}

const closeDeleteModal = () => {
  deleteModal.value.show = false
  deleteModal.value.user = null
}

const deleteUser = async () => {
  if (!deleteModal.value.user) return
  try {
    await axios.delete(`${API_BASE}/users/${deleteModal.value.user.id}`)
    showAlert(`Akun "${deleteModal.value.user.username}" berhasil dihapus.`)
    closeDeleteModal()
    fetchUsers()
  } catch (err) {
    console.error('Failed to delete user:', err)
    showAlert(err.response?.data?.error || 'Gagal menghapus pengguna.', 'danger')
  }
}

// Formatting helpers
const formatRole = (role) => {
  switch (role) {
    case 'super_admin': return 'Super Admin'
    case 'admin': return 'Admin'
    case 'user': return 'User Biasa'
    default: return role
  }
}

const getRoleBadgeType = (role) => {
  switch (role) {
    case 'super_admin': return 'expensive' // Crimson Red badge
    case 'admin': return 'fair' // Yellow/Orange badge
    case 'user': return 'new' // Blue badge
    default: return 'new'
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

onMounted(() => {
  fetchUsers()
})
</script>

<style scoped>
.user-management-container {
  max-width: 1080px;
  margin: 0 auto;
}

.badge-self {
  background: var(--color-accent-glow);
  color: var(--color-accent);
  border: 1px solid rgba(99, 102, 241, 0.25);
  font-size: 10px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 4px;
  text-transform: uppercase;
}

.self-row {
  background: rgba(99, 102, 241, 0.02) !important;
}

/* Alert Notification Panel */
.alert {
  padding: 12px 18px;
  border-radius: 10px;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 12px;
  line-height: 1.4;
}

.alert-success {
  background-color: var(--color-success-bg);
  border: 1px solid var(--color-success-border);
  color: var(--color-success);
}

.alert-danger {
  background-color: var(--color-danger-bg);
  border: 1px solid var(--color-danger-border);
  color: var(--color-danger);
}

/* Action buttons */
.action-icon-btn {
  width: 28px;
  height: 28px;
  border-radius: 6px;
  border: 1px solid var(--border-color);
  background: var(--bg-card);
  color: var(--text-secondary);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
}

.action-icon-btn:hover:not(:disabled) {
  color: var(--text-primary);
  border-color: var(--border-color-hover);
}

.edit-btn:hover:not(:disabled) {
  background: var(--color-accent-glow);
  color: var(--color-accent) !important;
  border-color: rgba(99, 102, 241, 0.3) !important;
}

.delete-btn:hover:not(:disabled) {
  background: var(--color-danger-bg);
  color: var(--color-danger) !important;
  border-color: var(--color-danger-border) !important;
}

.action-icon-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
  background: transparent;
  border-color: var(--border-color);
}

.spinner-small {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-radius: 50%;
  border-top-color: #ffffff;
  animation: spin 0.8s linear infinite;
  display: inline-block;
  margin-right: 6px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
