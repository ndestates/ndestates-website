package database

import (
	"nd-estates-website/internal/dto"
	"sync"

	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

var dummyServices []dto.Service
var dummyServicesOnce sync.Once

func getDummyServices() []dto.Service {
	dummyServicesOnce.Do(func() {
		dummyServices = []dto.Service{
			{
				Title:       pp.NewText("Sales"),
				Slug:        pp.NewText("sales"),
				Summary:     pp.NewText("If you are considering selling your property, please give us a call to benefit from our many years of property experience. We require Apartments and Houses in all price ranges for waiting applicants."),
				BannerImage: pp.NewImage("@/lib/img/services/sales.jpg"),
				FullDescription: pp.NewRichText([]string{
					"We provide a full and comprehensive service of Estate Agency and Home Finding services, property sales and lettings of all properties, from the first-time buyer to private luxury properties with advertising in the local press on our website and our occasional leaflets distributed locally.",
					"We currently have many applicants looking to purchase and to rent, and we are always seeking new Instructions for Sales and Lettings. We are happy to meet you at your property or please call in to see us at 8b Spectrum, Gloucester Street, St Helier, JE2 3DB, to discuss your requirements or register here.",
					"Our sales service is designed to offer you the full Estate Agency service. Nick Dodsley has over 40 years of conveyancing and agency experience dealing with all values of residential and commercial property together with leases. In addition to Nick, our sales staff have over 60 years of combined experience. So you have an agency with expertise unrivalled by any other Estate Agency.",
					"We will attend your property to provide a free verbal valuation. All of our agents have extensive property experience from the owner of the business through to all our sales staff. We will give you our assessment using comparable properties, and our historical data and we also use data from the Public Registry which is accessed on a weekly basis.",
					"Our sole agency sale fee is 1% plus GST. Our multi-agency fee depends upon the number of other agents already instructed. All our fees are subject to GST currently at the rate of 5% on the fee. You will receive our full advertising service for your property.",
					"When you instruct us to market your property, we will also, where applicable, look at your contract, where appropriate, and make you aware at an early stage of anything which may be an issue in respect of the boundaries of your property.",
					"We use lots of photographs to tell the story of your home and its unique features. Whether you are selling or letting, we now include a 360 tour of the property hosted on our 360 portal. We include floor plans in our listings as standard.",
					"We will conduct accompanied viewings around a property where the owner has granted us access to the property. The viewing will be arranged in conjunction with the owner of a property and will take place at a time which is suitable both to the owner and prospective viewer.",
				}),
			},
			{
				Title:       pp.NewText("Lettings & Management"),
				Slug:        pp.NewText("lettings-management"),
				Summary:     pp.NewText("We offer full Letting and Management Services in Jersey for both houses and apartments to give you peace of mind in looking after your property assets."),
				BannerImage: pp.NewImage("@/lib/img/services/lettings-management.jpg"),
				FullDescription: pp.NewRichText([]string{
					"ND Estates offer full Letting and Management Services in Jersey for both houses and apartments. We work to the highest standards to guarantee that the letting of your property runs as smoothly as possible. We provide a proactive management approach to give you complete peace of mind.",
					"Our Letting and Management fees are payable in advance in one sum upon signing of the lease or we can arrange alternatives to suit you.",
					"Our service includes rental valuation and lettings advice, comprehensive advertising strategy with professional photography, 360 tours, floor plans, and digital mapping. Your property will be advertised via our website, Places, and Social Media.",
					"We handle credit reference checks together with employment and previous Landlord references for tenants. We prepare the lease and negotiate tenancy terms for signature by the landlord and tenant.",
					"We assist with registration for the tenant's deposit to be transferred via the Landlord's nominated bank account to the Jersey MyDeposit scheme. Landlords are legally responsible for ensuring the deposit is paid into the scheme.",
					"We prepare the Inventory and Schedule of Condition Report including Photographic Schedule to comply with the Residential Tenancy Condition Reports Jersey Order 2014.",
					"We arrange Electrical and Gas Safety Checks to comply with the Rented Dwellings Minimum Standards and Prescribed Hazards Jersey Order 2018. Six monthly property inspections and annual boiler services are also arranged if required.",
					"We have an experienced team in both Residential and Block Management both through ND Estates and through our affiliated Company, ND Property Management Limited.",
				}),
			},
			{
				Title:       pp.NewText("Valuation"),
				Slug:        pp.NewText("valuation"),
				Summary:     pp.NewText("We are happy to provide a Free Valuation for Sales and Lettings and offer competitive sole agency fees and multi-agency instructions. We require properties of all types for sales and lettings."),
				BannerImage: pp.NewImage("@/lib/img/services/valuation.jpg"),
				FullDescription: pp.NewRichText([]string{
					"ND Estates is a member of the Jersey Estate Agents Association, NAEA Propertymark, ARLA Propertymark and The Property Ombudsman. Our owner, Nick Dodsley, is a former President of the Jersey Estate Agents' Association, a role which he held between 2021 and 2024.",
					"We offer competitive sole-agency fees and multi-agency instructions. We require properties of all types for both sales and lettings. Please book your valuation below.",
					"We are a qualified agent business owner, not a one-person band, and have an office in town. We offer competitive fees for Sole and Multi-Agency, professional photography and marketing, 360 tours, and 15 years of practice local Estate Agency.",
					"With over 40 years of experience in local Conveyancing and Estate Agency combined, we have an experienced team of Sales and Lettings Agents each dedicated to their discipline.",
					"With Nick, you get direct access and contact with the principal of the firm at all times. No intermediaries, no delays. Trust and transparency with open communication and a clear step-by-step plan tailored just for you.",
					"Leverage Nick's wealth of knowledge to get the most value for your property. From staging tips to understanding market trends, he's got you covered. Enjoy the privilege of a relationship-focused service where your needs, preferences, and goals are always the top priority.",
				}),
			},
			{
				Title:       pp.NewText("Letting only"),
				Slug:        pp.NewText("letting-only"),
				Summary:     pp.NewText("Our letting only service is designed to make the letting of your property as easy as possible. We will prepare a lease and condition report but thereafter you deal with management of your property."),
				BannerImage: pp.NewImage("@/lib/img/services/letting-only.jpg"),
				FullDescription: pp.NewRichText([]string{
					"We advertise your property and conduct viewings on your behalf. We also prepare a lease and condition report but thereafter you deal with the management of your property.",
					"Our service includes a rental appraisal visit, floor plans, aerial plans, and Google Street View if available. We provide a comprehensive advertising strategy where your property will be advertised on all our Social Media sites as well as our retail outlet.",
					"All suitable applicants registered on our database will be contacted. Full written particulars are available via our website. Suitable applicants wishing to view your property can do so 6 days a week.",
					"Credit reference checks together with personal and work references will be obtained for tenants. We prepare the lease in duplicate for signature by the landlord and tenant upon successful letting of the property.",
					"We prepare the Inventory and Condition Report including Photographic Schedule if required by the Landlord. An additional fee will be required for us to conduct this.",
					"We assist the Landlord where requested with registration for the tenant's deposit to be transferred via the Landlord's nominated bank account to the Jersey MyDeposit scheme.",
					"We check tenants into the Property at the commencement of the lease or licence. All viewings and the handover of the property are conducted by employees of ND Estates unless specifically requested otherwise by the Landlord.",
				}),
			},
		}
	})
	return dummyServices
}
