// Code generated from the Realtime Register API description. DO NOT EDIT.

// Package realtimeregister is a client of the Realtime Register api: domains, contacts, DNS,
// SSL certificates and the rest of what a reseller does at the registry.
//
// New builds a [Client], which holds one service per group of operations, as the api
// reference groups them. Each operation returns a request; its methods set the optional
// parameters, and Execute sends it:
//
//	client, err := realtimeregister.New(os.Getenv("RTR_API_KEY"), "widgets")
//	if err != nil {
//		log.Fatal(err)
//	}
//	domain, _, err := client.DomainsAPI.GetDomain(ctx, "example.com").Execute()
//
// A listing also reads every page (Pages, Entities), every record in one answer (Export,
// ExportTo) or only how many there are (Count). A command that starts a process answers a
// [ProcessResponse]; one the api can price has ExecuteAsQuote. Every failure the api answers
// is an [*APIError], the error of its type where the api names one ([*ObjectExistsError],
// [*ValidationError], ...), and a call that got no answer at all fails with a
// [*TransportError].
//
// The api reference describes every operation: https://realtimeregister.com/docs/api/
package realtimeregister
