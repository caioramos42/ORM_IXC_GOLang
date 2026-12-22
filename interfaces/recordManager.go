package interfaces

// IRecordManager performs IXC record mutations for one table.
type IRecordManager interface {
	InsertRecord(table string, body []byte) error
	UpdateRecord(table string, id string, body []byte) error
	DeleteRecord(table string, id string) error
}
