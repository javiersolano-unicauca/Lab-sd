package modelos

import "encoding/json"

type MetadataAudio struct {
	titulo string
	duracion int
	tipo string
	disponible bool
}

func (this *MetadataAudio) GetTitulo() string {
	return this.titulo
}

func (this *MetadataAudio) SetTitulo(titulo string) {
	this.titulo = titulo
}

func (this *MetadataAudio) GetDuracion() int {
	return this.duracion
}

func (this *MetadataAudio) SetDuracion(duracion int) {
	this.duracion = duracion
}

func (this *MetadataAudio) GetTipo() string {
	return this.tipo
}

func (this *MetadataAudio) SetTipo(tipo string) {
	this.tipo = tipo
}

func (this *MetadataAudio) GetDisponible() bool {
	return this.disponible
}

func (this *MetadataAudio) SetDisponible(disponible bool) {
	this.disponible = disponible
}

func (m MetadataAudio) MarshalJSON() ([]byte, error) {

	return json.Marshal(struct {
		Titulo string `json:"titulo"`
		Duracion int `json:"duracion"`
		Tipo string `json:"tipo"`
		Disponible bool `json:"disponible"`
	}{
		Titulo: m.titulo,
		Duracion: m.duracion,
		Tipo: m.tipo,
		Disponible: m.disponible,
	})
}

func (m *MetadataAudio) UnmarshalJSON(data []byte) error {
	aux := struct {
		Titulo string `json:"titulo"`
		Duracion int `json:"duracion"`
		Tipo string `json:"tipo"`
		Disponible bool `json:"disponible"`
	}{}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	
	m.titulo = aux.Titulo
	m.duracion = aux.Duracion
	m.tipo = aux.Tipo
	m.disponible = aux.Disponible
	return nil
}