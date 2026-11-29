package provider_test

import (
	"context"

	"github.com/PaloAltoNetworks/pango/network/interface/ethernet"
	"github.com/PaloAltoNetworks/terraform-provider-panos/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CopyFromPango", func() {
	DescribeTable("refreshing a nested list of objects",
		func(priorNames, deviceNames []string) {
			ctx := context.Background()
			var state provider.EthernetInterfaceResourceModel
			var priorIPs []ethernet.Layer3Ip
			for _, name := range priorNames {
				priorIPs = append(priorIPs, ethernet.Layer3Ip{Name: name})
			}
			prior := ethernet.Entry{
				Name:   "ethernet1/1",
				Layer3: &ethernet.Layer3{Ip: priorIPs},
			}
			diags := state.CopyFromPango(ctx, nil, nil, &prior, nil)
			Expect(diags.HasError()).To(BeFalse(), "%v", diags)

			var deviceIPs []ethernet.Layer3Ip
			if deviceNames != nil {
				deviceIPs = make([]ethernet.Layer3Ip, len(deviceNames))
			}
			gateway := "192.0.2.254"
			for idx, name := range deviceNames {
				deviceIPs[idx] = ethernet.Layer3Ip{Name: name, SdwanGateway: &gateway}
			}
			device := ethernet.Entry{
				Name:   "ethernet1/1",
				Layer3: &ethernet.Layer3{Ip: deviceIPs},
			}
			diags = state.CopyFromPango(ctx, nil, nil, &device, nil)
			Expect(diags.HasError()).To(BeFalse(), "%v", diags)

			var layer3 provider.EthernetInterfaceResourceLayer3Object
			diags = state.Layer3.As(ctx, &layer3, basetypes.ObjectAsOptions{})
			Expect(diags.HasError()).To(BeFalse(), "%v", diags)
			Expect(layer3.Ips.IsNull()).To(Equal(len(priorNames) == 0 && len(deviceNames) == 0))

			var entries []provider.EthernetInterfaceResourceLayer3IpsObject
			diags = layer3.Ips.ElementsAs(ctx, &entries, false)
			Expect(diags.HasError()).To(BeFalse(), "%v", diags)
			Expect(entries).To(HaveLen(len(deviceNames)))
			for idx, entry := range entries {
				Expect(entry.Name).To(Equal(types.StringValue(deviceNames[idx])))
				Expect(entry.SdwanGateway).To(Equal(types.StringValue(gateway)))
			}
		},
		Entry("removes a trailing entry", []string{"192.0.2.1/24", "192.0.2.2/24"}, []string{"192.0.2.1/24"}),
		Entry("removes multiple trailing entries", []string{"192.0.2.1/24", "192.0.2.2/24", "192.0.2.3/24"}, []string{"192.0.2.1/24"}),
		Entry("removes a middle entry without retaining the old tail", []string{"192.0.2.1/24", "192.0.2.2/24", "192.0.2.3/24"}, []string{"192.0.2.1/24", "192.0.2.3/24"}),
		Entry("removes all entries when the device list is nil", []string{"192.0.2.1/24", "192.0.2.2/24"}, []string(nil)),
		Entry("removes all entries when the device list is empty", []string{"192.0.2.1/24", "192.0.2.2/24"}, []string{}),
		Entry("appends new entries", []string{"192.0.2.1/24"}, []string{"192.0.2.1/24", "192.0.2.2/24"}),
		Entry("updates existing entries", []string{"192.0.2.1/24", "192.0.2.2/24"}, []string{"192.0.2.1/24", "192.0.2.2/24"}),
		Entry("follows device order", []string{"192.0.2.1/24", "192.0.2.2/24"}, []string{"192.0.2.2/24", "192.0.2.1/24"}),
		Entry("populates a null list", []string(nil), []string{"192.0.2.1/24"}),
		Entry("preserves an absent list", []string(nil), []string(nil)),
	)
})
