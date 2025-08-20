package entity

type recordType int32

const (
	RecordTypeUnknown recordType = iota
	RecordTypeText
	RecordTypeFile
	RecordTypeCredentials
)

type RecordInfo struct{
	ID         string
	Name       string
	Type       recordType
}

type Record struct {
	*RecordInfo
	Credential *Credential
	Text       *Text
	File       *File
}

type Credential struct {
	Username string
	Password string
}

type Text struct {
	Content string
}

type File struct {
	FileSize    int64
	FileHash    string
	ContentType string
}
