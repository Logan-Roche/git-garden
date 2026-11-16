async function request(method, url, body) {
  const res = await fetch(url, {
    method,
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `Something went wrong (${res.status}).`);
  return data;
}

export const api = {
  garden: () => request("GET", "/api/garden"),
  plants: () => request("GET", "/api/plants"),
  plantings: (on, bedId) =>
    request("GET", `/api/plantings?on=${on}${bedId ? `&bed_id=${bedId}` : ""}`),
  timeline: () => request("GET", "/api/timeline"),
  compare: (from, to) => request("GET", `/api/compare?from=${from}&to=${to}`),
  createBed: (body) => request("POST", "/api/beds", body),
  updateBed: (id, body) => request("PATCH", `/api/beds/${id}`, body),
  history: (bedId, row, col) =>
    request("GET", `/api/beds/${bedId}/squares/${row}/${col}/history`),
  rotationCheck: (bedId, plantId, on) =>
    request("GET", `/api/beds/${bedId}/rotation-check?plant_id=${plantId}&on=${on}`),
  plant: (bedId, body) => request("POST", `/api/beds/${bedId}/plantings`, body),
  pull: (plantingId, removedOn) =>
    request("POST", `/api/plantings/${plantingId}/remove`, { removed_on: removedOn }),
};
