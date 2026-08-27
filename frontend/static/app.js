const editor = document.getElementById('fml-input');
const preview = document.getElementById('preview');
const entriesList = document.getElementById('entries-list');


async function previewFML() {
  const resp = await fetch('/api/preview', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content: editor.value })
  });

  const data = await resp.json();
  if (!resp.ok || !data.valid) {
    preview.innerHTML = `<p class="error">${data.error || 'Invalid FML document.'}</p>`;
    return;
  }

  preview.innerHTML = data.html;
}

async function loadEntries() {
  const resp = await fetch('/api/entries');
  const entries = await resp.json();
  entriesList.innerHTML = '';
  entries.forEach((entry) => {
    const item = document.createElement('li');
    item.textContent = `${entry.title} (${entry.id})`;
    item.addEventListener('click', async () => {
      const res = await fetch(`/api/entry?id=${encodeURIComponent(entry.id)}`);
      const record = await res.json();
      editor.value = record.content;
      await previewFML();
    });
    entriesList.appendChild(item);
  });
}

async function saveEntry() {
  const resp = await fetch('/api/entries', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content: editor.value })
  });

  const data = await resp.json();
  if (!resp.ok) {
    preview.innerHTML = `<p class="error">${data || 'Unable to save entry.'}</p>`;
    return;
  }

  await loadEntries();
  preview.innerHTML = `<p>Saved as ${data.id}</p>`;
}

document.getElementById('preview-btn').addEventListener('click', previewFML);
document.getElementById('save-btn').addEventListener('click', saveEntry);
document.getElementById('load-btn').addEventListener('click', async () => {
  const resp = await fetch('/sample.fml');
  editor.value = await resp.text();
  previewFML();
});

loadEntries();

