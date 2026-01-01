<template>
  <q-page padding>
    <div class="row q-col-gutter-md">
      <div class="col-7">
        <q-card>
          <q-card-section>
            <div class="text-h6">Studies</div>
            <div class="text-caption">Project: {{ projectId || "(not set)" }}</div>
          </q-card-section>

          <q-card-section>
            <!-- If no projectId, allow manual paste -->
            <div v-if="!projectId" class="q-mb-md row items-center">
              <div class="col">
                <q-input v-model="manualPid" label="Paste ProjectID (from upload response)" />
              </div>
              <div class="col">
                <q-btn label="Load Project" color="primary" @click="loadManualProject" />
              </div>
            </div>

            <q-table
              class="fixed-table"
              :rows="studies"
              :columns="columns"
              row-key="studyId"
              :loading="loading"
              flat
            >
              <template v-slot:body-cell-title="props">
                <q-td class="ellipsis">
                <q-tooltip>{{ props.row.title }}</q-tooltip>
                <a
                  href="#"
                  class="ellipsis block"
                  @click.prevent="openDetail(props.row)"
                >
                {{ props.row.title || props.row.Title }}
                </a>
                </q-td>
              </template>

              <template v-slot:body-cell-actions="props">
                <q-td align="right">
                  <q-btn size="sm" dense label="AI Suggest" @click="aiSuggest(props.row)" />
                  <q-btn size="sm" dense color="positive" label="Include" @click="manualDecision(props.row, 'included')" />
                  <q-btn size="sm" dense color="negative" label="Exclude" @click="manualDecision(props.row, 'excluded')" />
                </q-td>
              </template>
            </q-table>
          </q-card-section>

          <q-card-actions align="right">
            <q-btn label="Export Excel" color="primary" @click="exportExcel" />
            <q-btn label="Refresh" flat @click="fetchStudies" />
          </q-card-actions>
        </q-card>
      </div>

      <div class="col-5">
        <!-- StudyDetail shows when a study is selected. Listen for decision events emitted by child -->
        <study-detail
          v-if="selectedStudy"
          :study="selectedStudy"
          @decision="onStudyDecision"
        />
      </div>
    </div>
  </q-page>
</template>

<script setup>
import { ref, onMounted } from "vue";
import { api } from "boot/axios";
import StudyDetail from "components/StudyDetail.vue";
import { useQuasar } from "quasar";

const $q = useQuasar();

const studies = ref([]);
const selectedStudy = ref(null);
const loading = ref(false);

const columns = [
  {
    name: "ID",
    label: "ID",
    field: "ID",
    align: "left",
    style: "width: 90px",
    headerStyle: "width: 90px",
  },
  {
    name: "title",
    label: "Title",
    field: "title",
    align: "left",
    style: "width: 280px; white-space: normal",
    classes: "ellipsis",
    headerStyle: "width: 280px",
  },
  {
    name: "author",
    label: "Author",
    field: "author",
    style: "width: 160px",
    classes: "ellipsis",
    headerStyle: "width: 160px",
  },
  {
    name: "year",
    label: "Year",
    field: "year",
    align: "center",
    style: "width: 90px",
    headerStyle: "width: 90px",
  },
  {
    name: "decision",
    label: "Decision",
    field: "decision",
    style: "width: 120px",
    headerStyle: "width: 120px",
  },
  {
    name: "aiSuggestion",
    label: "AI Suggestion",
    field: "aiSuggestion",
    style: "width: 150px",
    headerStyle: "width: 150px",
  },
  {
    name: "actions",
    label: "Actions",
    field: "actions",
    align: "right",
    style: "width: 220px",
    headerStyle: "width: 220px",
  },
];



const projectId = ref(null);
const manualPid = ref("");

// Try to read project id from storage (be permissive about casing)
function readProjectIdFromStorage() {
  const stored = localStorage.getItem("sympro_last_project");
  if (stored) return stored;
  const resp = localStorage.getItem("sympro_last_project_response");
  if (resp) {
    try {
      const parsed = JSON.parse(resp);
      return parsed.projectId || parsed.ProjectID || parsed.ProjectId || null;
    } catch (e) {
      // ignore
      return e;
    }
  }
  return null;
}

onMounted(() => {
  projectId.value = readProjectIdFromStorage();
  if (!projectId.value) {
    $q.notify({ type: "warning", message: "No project selected. Paste ProjectID or upload a project first." });
    return;
  }
  fetchStudies();
});

async function loadManualProject() {
  if (!manualPid.value) {
    $q.notify({ type: "warning", message: "Enter a ProjectID" });
    return;
  }
  projectId.value = manualPid.value;
  localStorage.setItem("sympro_last_project", projectId.value);
  fetchStudies();
}

async function fetchStudies() {
  if (!projectId.value) return;
  loading.value = true;
  selectedStudy.value = null; // clear selection while loading
  try {
    const res = await api.get(`/api/projects/${projectId.value}/studies?decision=undecided`);
    const raw = res.data || [];
    // Normalize incoming study objects to predictable keys
    studies.value = raw.map((s) => {
      const studyId =
        s.studyId || s.StudyID || s.StudyId || s.id || s._id || s.studyID || null;
      return {
        studyId: studyId,
        ID: s.ID || s.Id || s.id || s.ID || "",
        title: s.title || s.Title || s.name || "",
        author: s.author || s.Author || "",
        year: s.year || s.Year || null,
        journal: s.journal || s.Journal || "",
        abstract: s.abstract || s.Abstract || "",
        article_type: s.article_type || s["Article type"] || s.ArticleType || "",
        decision: s.decision || s.Decision || "undecided",
        aiSuggestion: s.aiSuggestion || s.AISuggestion || s.ai_suggestion || null,
        aiConfidence: s.aiConfidence || s.AIConfidence || 0,
        aiReason: s.aiReason || s.AIReason || s.ai_reason || "",
        _raw: s,
      };
    });
  } catch (err) {
    console.error("fetchStudies err", err);
    $q.notify({ type: "negative", message: "Failed to fetch studies" });
  } finally {
    loading.value = false;
  }
}

function openDetail(row) {
  // row should be a normalized object from studies.value
  // if row._raw exists then it's normalized; otherwise we set selectedStudy directly
  selectedStudy.value = row;
}

async function aiSuggest(row) {
  if (!row || !row.studyId) {
    $q.notify({ type: "warning", message: "Invalid study (missing studyId)" });
    return;
  }
  try {
    const res = await api.post(`/api/studies/${row.studyId}/ai-suggest`);
    $q.notify({ type: "positive", message: `AI: ${res.data.suggestion} (${res.data.confidence})` });
    // update local row
    row.aiSuggestion = res.data.suggestion;
    row.aiConfidence = res.data.confidence;
    row.aiReason = res.data.reasoning || res.data.aiReason || row.aiReason;
    // refresh to get latest values
    await fetchStudies();
  } catch (err) {
    console.error("aiSuggest err", err);
    $q.notify({ type: "negative", message: "AI suggest failed" });
  }
}

async function manualDecision(row, decision) {
  if (!row || !row.studyId) {
    $q.notify({ type: "warning", message: "Invalid study (missing studyId)" });
    return;
  }
  try {
    await api.patch(`/api/studies/${row.studyId}/decision`, { decision });
    $q.notify({ type: "positive", message: `Marked ${decision}` });
    // Refresh list and clear selection if the selected study was decided
    await fetchStudies();
    if (selectedStudy.value && selectedStudy.value.studyId === row.studyId) {
      selectedStudy.value = null;
    }
  } catch (err) {
    console.error("manualDecision err", err);
    $q.notify({ type: "negative", message: "Update failed" });
  }
}

// Handler for StudyDetail emitted decision events
function onStudyDecision(decision) {
  if (!selectedStudy.value) {
    $q.notify({ type: "warning", message: "No study selected" });
    return;
  }
  manualDecision(selectedStudy.value, decision);
}

async function exportExcel() {
  if (!projectId.value) {
    $q.notify({ type: "warning", message: "No project selected to export" });
    return;
  }
  try {
    const res = await api.get(`/api/projects/${projectId.value}/export`, { responseType: "blob" });
    const url = window.URL.createObjectURL(new Blob([res.data]));
    const link = document.createElement("a");
    link.href = url;
    link.setAttribute("download", `export_${projectId.value}.xlsx`);
    document.body.appendChild(link);
    link.click();
    link.remove();
    $q.notify({ type: "positive", message: "Export started" });
  } catch (err) {
    console.error("exportExcel err", err);
    $q.notify({ type: "negative", message: "Export failed" });
  }
}
</script>
