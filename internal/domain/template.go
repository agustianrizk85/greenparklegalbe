package domain

// itemSpec is the static blueprint of one legal deliverable, shared by every
// project. It is the canonical business process for Legal & Perizinan.
type itemSpec struct {
	id       string
	category string
	group    string
	name     string
	pic      string // staff username
}

// PIC usernames of the legal / permit staff. Assumption: three staff members,
// each broadly responsible for a slice of the process (land, permits, tax vs.
// splitzing / consumer deeds). Assignments are dynamic and can be reassigned.
const (
	PicLegal1 = "legal1"
	PicLegal2 = "legal2"
	PicLegal3 = "legal3"
)

// deliverableTemplate is the canonical legal deliverable tree instantiated for
// every project. This is an ASSUMED, sensible model of a property developer's
// legal & permit workflow — the department can refine categories, items and PIC
// routing. Source: the task brief (documented assumption).
//
// Category -> (Group == Category by default) -> Items.
var deliverableTemplate = []itemSpec{
	// ---- Legalitas Lahan (land legality) -------------------------------
	{"lahan-sertifikat-induk", "Legalitas Lahan", "Legalitas Lahan", "Sertifikat Induk", PicLegal1},
	{"lahan-ajb", "Legalitas Lahan", "Legalitas Lahan", "AJB Lahan", PicLegal1},
	{"lahan-roya", "Legalitas Lahan", "Legalitas Lahan", "Pelunasan / Roya", PicLegal1},
	{"lahan-pengecekan", "Legalitas Lahan", "Legalitas Lahan", "Pengecekan Sertifikat", PicLegal1},

	// ---- Perizinan (permits) -------------------------------------------
	{"izin-kkpr", "Perizinan", "Perizinan", "PKKPR / KKPR", PicLegal2},
	{"izin-siteplan", "Perizinan", "Perizinan", "Pengesahan Siteplan", PicLegal2},
	{"izin-pbg", "Perizinan", "Perizinan", "IMB / PBG", PicLegal2},
	{"izin-lingkungan", "Perizinan", "Perizinan", "Izin Lingkungan (UKL-UPL / SPPL)", PicLegal2},
	{"izin-slf", "Perizinan", "Perizinan", "SLF", PicLegal2},

	// ---- Splitzing / Pemecahan (subdivision) ---------------------------
	{"split-pemecahan", "Splitzing/Pemecahan", "Splitzing/Pemecahan", "Pemecahan Sertifikat per Blok", PicLegal3},
	{"split-peta-bidang", "Splitzing/Pemecahan", "Splitzing/Pemecahan", "Peta Bidang", PicLegal3},
	{"split-shm-hgb", "Splitzing/Pemecahan", "Splitzing/Pemecahan", "Pengurusan SHM/HGB per Unit", PicLegal3},

	// ---- Akta Konsumen (consumer deeds) --------------------------------
	{"akta-ppjb", "Akta Konsumen", "Akta Konsumen", "PPJB", PicLegal3},
	{"akta-ajb", "Akta Konsumen", "Akta Konsumen", "AJB Konsumen", PicLegal3},
	{"akta-balik-nama", "Akta Konsumen", "Akta Konsumen", "Balik Nama", PicLegal3},

	// ---- Pajak & Retribusi (tax & levies) ------------------------------
	{"pajak-bphtb", "Pajak & Retribusi", "Pajak & Retribusi", "BPHTB", PicLegal1},
	{"pajak-pph-final", "Pajak & Retribusi", "Pajak & Retribusi", "PPh Final", PicLegal1},
	{"pajak-validasi", "Pajak & Retribusi", "Pajak & Retribusi", "Validasi Pajak", PicLegal1},
}

// CategoryOrder is the canonical display order of the top-level categories.
var CategoryOrder = []string{
	"Legalitas Lahan",
	"Perizinan",
	"Splitzing/Pemecahan",
	"Akta Konsumen",
	"Pajak & Retribusi",
}

// NewItemTree instantiates a fresh legal deliverable tree (all items in "todo")
// for a newly seeded or added project.
func NewItemTree() []Item {
	items := make([]Item, 0, len(deliverableTemplate))
	for _, s := range deliverableTemplate {
		items = append(items, Item{
			ID: s.id, Category: s.category, Group: s.group,
			Name: s.name, PIC: s.pic, Status: StatusTodo,
		})
	}
	return items
}

/* ---- Template as a read-only master tree -------------------------------- */

// TemplateItem is one leaf of the master deliverable template (no process
// state — just the fixed structure: what it is and who owns it).
type TemplateItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	PIC  string `json:"pic"`
}

// TemplateGroup is a mid-level grouping and its leaves.
type TemplateGroup struct {
	Group string         `json:"group"`
	Items []TemplateItem `json:"items"`
}

// TemplateCategory is a top-level category and its groups.
type TemplateCategory struct {
	Category string          `json:"category"`
	Groups   []TemplateGroup `json:"groups"`
}

// TemplateTree returns the deliverable template grouped category -> group ->
// item, preserving the canonical category order and first-seen group order.
// This is MASTER reference data, identical for every project.
func TemplateTree() []TemplateCategory {
	byCat := map[string]map[string][]TemplateItem{}
	groupOrder := map[string][]string{}
	for _, s := range deliverableTemplate {
		groups, ok := byCat[s.category]
		if !ok {
			groups = map[string][]TemplateItem{}
			byCat[s.category] = groups
		}
		if _, seen := groups[s.group]; !seen {
			groupOrder[s.category] = append(groupOrder[s.category], s.group)
		}
		groups[s.group] = append(groups[s.group], TemplateItem{ID: s.id, Name: s.name, PIC: s.pic})
	}

	out := []TemplateCategory{}
	for _, cat := range CategoryOrder {
		groups, ok := byCat[cat]
		if !ok {
			continue
		}
		tc := TemplateCategory{Category: cat}
		for _, gname := range groupOrder[cat] {
			tc.Groups = append(tc.Groups, TemplateGroup{Group: gname, Items: groups[gname]})
		}
		out = append(out, tc)
	}
	return out
}
