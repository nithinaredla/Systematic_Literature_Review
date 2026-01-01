<template>
  <q-page padding>
    <q-card class="q-pa-md" style="max-width: 1000px; margin: auto;">
      <div class="text-h6">Create Project — Upload Protocol & Studies</div>

      <q-form @submit.prevent="upload">
        <div class="row q-col-gutter-md q-mt-md">
          <div class="col-6">
            <q-input v-model="name" label="Project Name" />
            <q-input v-model="description" label="Description" type="textarea" class="q-mt-sm" />
            <q-select v-model="llmProvider" :options="llmOptions" label="LLM Provider" class="q-mt-sm" />
            <q-input v-model="llmApiKey" label="LLM API Key (for provider)" class="q-mt-sm" />
            <q-file v-model="protocolFile" label="Protocol Excel (.xlsx)" accept=".xlsx" class="q-mt-sm" />
            <q-file v-model="studiesFile" label="Studies Excel (.xlsx)" accept=".xlsx" class="q-mt-sm" />
            <q-btn label="Upload Project" type="submit" color="primary" class="q-mt-sm" />
          </div>

          <div class="col-6">
            <q-card flat bordered>
              <q-card-section>
                <div class="text-subtitle1">Notes</div>
                <div class="text-caption q-mt-sm">
                  - Protocol must have header row.<br />
                  - Studies must contain: ID, Author, Year, Title, Journal, Abstract, Article type.<br />
                  - For local testing use provider: <strong>mock</strong>.<br />
                </div>
              </q-card-section>
            </q-card>
          </div>
        </div>
      </q-form>
    </q-card>
  </q-page>
</template>

<script setup>
import { ref } from "vue";
import { api } from "boot/axios";
import { useRouter } from "vue-router";
import { useQuasar } from "quasar";

const $q = useQuasar();
const router = useRouter();

const name = ref("");
const description = ref("");
const llmProvider = ref("mock");
const llmOptions = ["openrouter", "gemini", "openai", "groq"];
const llmApiKey = ref("");
const protocolFile = ref(null);
const studiesFile = ref(null);

async function upload() {
  if (!name.value || !protocolFile.value || !studiesFile.value) {
    $q.notify({ type: "warning", message: "Provide project name and both files" });
    return;
  }

  const fd = new FormData();
  fd.append("name", name.value);
  fd.append("description", description.value || "");
  fd.append("llmProvider", llmProvider.value);
  fd.append("llmApiKey", llmApiKey.value || "");
  // q-file may supply a FileList rather than File
  const proto = protocolFile.value && protocolFile.value[0] ? protocolFile.value[0] : protocolFile.value;
  const studs = studiesFile.value && studiesFile.value[0] ? studiesFile.value[0] : studiesFile.value;
  fd.append("protocol", proto);
  fd.append("studies", studs);

  try {
    const res = await api.post("/api/projects/upload", fd, {
      headers: { "Content-Type": "multipart/form-data" },
    });
    $q.notify({ type: "positive", message: "Project uploaded" });
    // Save projectId for dashboard usage
    
  // Determine project id robustly (backend might return ProjectID or projectId)
  const pid = res.data.projectId || res.data.ProjectID || res.data.ProjectId;
  if (pid) {
    localStorage.setItem("sympro_last_project", pid);
  } else {
    // fallback: store full response so you can inspect it
    localStorage.setItem("sympro_last_project_response", JSON.stringify(res.data));
  }
    router.push("/dashboard");
  } catch (err) {
    console.error(err);
    $q.notify({ type: "negative", message: "Upload failed" });
  }
}
</script>
