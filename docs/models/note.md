#  Note Fields

* `Name` (string)
* `Tags` (array of strings | optional/empty)
* `Description` (string | optional/empty)
* `Note` (string)

Example Go struct:

```Go
type Note struct {
	Name        string   `yaml:"Name" json:"name"`
	Tags        []string `yaml:"Tags" json:"tags,omitempty"`
	Description string   `yaml:"Description" json:"description,omitempty"`
	Note        string   `yaml:"Note" json:"note"`
}
```
Example YAML data. Note `infols.yaml` is a bare list []Note.

```yaml
- Name: Name 1
  Tags: [ "foo", "bar" ]
  Description: Description 1
  Note: |
    note1 line 1
    note1 line 2
- Name: Name 2
  Tags: [ "zap", "zar" ]
  Description: Description 2
  Note: |
    note2 line 1
    note2 line 2
```
