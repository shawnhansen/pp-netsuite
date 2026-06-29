package netsuite

import (
	"fmt"
	"strings"
)

var recordPaths = map[string]string{
	"invoice":         "/app/accounting/transactions/custinvc.nl?id=%s",
	"custinvc":        "/app/accounting/transactions/custinvc.nl?id=%s",
	"salesorder":      "/app/accounting/transactions/salesord.nl?id=%s",
	"sales_order":     "/app/accounting/transactions/salesord.nl?id=%s",
	"salesord":        "/app/accounting/transactions/salesord.nl?id=%s",
	"purchaseorder":   "/app/accounting/transactions/purchord.nl?id=%s",
	"purchase_order":  "/app/accounting/transactions/purchord.nl?id=%s",
	"purchord":        "/app/accounting/transactions/purchord.nl?id=%s",
	"vendorbill":      "/app/accounting/transactions/vendbill.nl?id=%s",
	"vendor_bill":     "/app/accounting/transactions/vendbill.nl?id=%s",
	"vendbill":        "/app/accounting/transactions/vendbill.nl?id=%s",
	"payment":         "/app/accounting/transactions/custpymt.nl?id=%s",
	"customerpayment": "/app/accounting/transactions/custpymt.nl?id=%s",
	"custpymt":        "/app/accounting/transactions/custpymt.nl?id=%s",
	"journal":         "/app/accounting/transactions/journal.nl?id=%s",
	"journalentry":    "/app/accounting/transactions/journal.nl?id=%s",
	"creditmemo":      "/app/accounting/transactions/credmemo.nl?id=%s",
	"credit_memo":     "/app/accounting/transactions/credmemo.nl?id=%s",
	"credmemo":        "/app/accounting/transactions/credmemo.nl?id=%s",
	"customer":        "/app/common/entity/custjob.nl?id=%s",
	"custjob":         "/app/common/entity/custjob.nl?id=%s",
	"vendor":          "/app/common/entity/vendor.nl?id=%s",
	"employee":        "/app/common/entity/employee.nl?id=%s",
	"report":          "/app/reporting/reportrunner.nl?cr=%s",
}

func RecordURL(webBaseURL, recordType, id string) (string, bool) {
	path, ok := recordPaths[normalizeRecordType(recordType)]
	if !ok {
		return "", false
	}
	return strings.TrimRight(webBaseURL, "/") + fmt.Sprintf(path, id), true
}

func normalizeRecordType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "-", "_")
	return value
}
