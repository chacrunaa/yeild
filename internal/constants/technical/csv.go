package technical

// UTF8BOM — UTF-8 BOM prefix for correct display of Cyrillic in Excel.
// A string constant (rather than a []byte variable) is immutable; on write
// it is wrapped in []byte(UTF8BOM).
const UTF8BOM = "\xEF\xBB\xBF"
