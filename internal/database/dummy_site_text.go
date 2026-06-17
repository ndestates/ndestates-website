package database

import (
	"nd-estates-website/internal/dto"
	"sync"

	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

var dummySiteText dto.SiteText
var dummySiteTextOnce sync.Once

func getDummySiteText() dto.SiteText {
	dummySiteTextOnce.Do(func() {
		dummySiteText = dto.SiteText{
			HomepageIntroHeading: pp.NewText("We put our expert Jersey property knowledge at the forefront of our business."),
			HomepageIntroBody: pp.NewRichText([]string{
				"Nick Dodsley (MNAEA, MARLA), the owner of ND Estates, is the current President of the Jersey Estate Agents' Association and has over 40 years of Jersey conveyancing legal experience with two major law firms in Jersey. We have been in the Estate Agency business since 2009 and have a unique knowledge among Jersey Estate Agents of the local property sale and lettings process.",
				"We specialise in sales, lettings and management of residential properties and have a dedicated team for each discipline. We also have an associated block management company, ND Property Management Limited, that manages Blocks of apartments for co-owners.",
				"If you are thinking of selling or letting a property, please give us a call to learn more about our sales, lettings and management services, or to book a valuation today.",
			}),
			AboutUsBody: pp.NewRichText([]string{
				"ND Estates is a Jersey estate agency established in 2009 by Nick Dodsley.",
				"We operate differently from some other estate agents in Jersey in that we are not solely commission-based. We perform as a team to assist you with your property needs whether you are looking to buy, rent, considering selling or letting or are disappointed with the service you are currently receiving from your current agent please call us today on 629009 to find out why our service is unique and how you will benefit from our tailored approach.",
				"## Our mission",
				"Our mission is to create and deliver a smooth stress-free customer experience throughout the home transaction process.",
				"We appreciate that there will be hurdles along the way but we are there to consider the vendor and applicant.",
				"Our combined knowledge of the processes of a local property transaction is unsurpassed in the local Estate Agency world.",
				"We aim to provide courteous, prompt and efficient service for clients, to consider the wishes of our client at all times, and to give prospective purchasers all information and assistance to enable the sale to progress without delay.",
				"When we are not in the office, you can contact us on our mobile, leave a message on voicemail or by e-mail, and we will endeavour to return your call or e-mail within the following few hours.",
				"We believe that even in the age of the internet we now have suitable modern premises from which to operate which complement our business and our service level.",
				"## Expertise & teamwork",
				"Our team of the Directors, Sales and Lettings Staff and Admin staff all have specialty areas. Our Directors are from legal and finance backgrounds.",
				"We're approachable and accessible, with a strong bias to making the complex simple.",
				"We work as a team, supporting each other and treating people with respect and knowledge.",
				"We are a driven and proactive team, responsible for pushing the business forward to new levels providing a new experience to the traditional Estate Agency",
			}),
			AboutUsTeamIntro: pp.NewRichText([]string{
				"Our professional and enthusiastic team is here to help you in all aspects of your property journey. Whether it's, buying, selling, renting or landlords, we are here to help you by providing professional property services and Jersey estate agency services.",
			}),
			AntiMoneyLaundering: pp.NewRichText([]string{
				"When an offer is accepted, and negotiations for the purchase or letting of a property are entered into, the prospective purchasers or prospective tenants will be required to produce photographic identification (Passport or Driving Licence) and proof of residency documentation showing your current home address, (a Current utility bill) together with confirmation of source of funds, source of wealth and details of mortgage and mortgage amount in respect of a purchase. A Purchaser or Tenant must also produce proof of their residential status. ND Holdings Limited must comply with the current Money Laundering Legislation.",
			}),
			JerseyHousingQualifications: pp.NewRichText([]string{
				"Jersey Property is subject to local Housing Law that controls the occupancy of the property. Unless the property is **registered status**, any property is only **available for occupancy** to persons who possess Jersey Housing Qualifications to live in a property in Jersey. You must provide your Residency Card to us to show proof of your residential status. If you do not possess Jersey Housing Qualifications, you may **own** the property but not live in it if the tenure is **share transfer** and there are **no** restrictions as to ownership. You are recommended to seek legal advice before you proceed with any transaction. **Legal advice should be sought in respect of this**.",
			}),
			Disclaimer: pp.NewRichText([]string{
				"These details are set out for guidance only and do not constitute an offer or contract. Applicants should not rely on them as statements or representations of fact or that the property, its services, systems, or equipment are in good working condition. Any reference to alterations to, or use of, any part of the property is not a statement that any planning, building regulations or other consent has been obtained. We rely on the information given to us by the Owner of the Property. No extras or contents mentioned in these particulars or shown in the photographs are necessarily included in the sale or letting and are included for descriptive purposes only. Any contents included with a sale are sold \"as is,\" and no warranty is implied or given by us as agents for the Owner or by the Owner. Floor plans and location plans are for information only and measurements are not guaranteed as to their accuracy. Measurements are taken between internal walls and shown on the floor plans attached to details and are taken to the widest and deepest point. Title, planning, building control, and survey matters must be verified by any applicant taking advice from their appropriate professional adviser. No person, being a principal, director, employee or consultant of ND Holdings Limited, has the authority to make or give any representation or warranty regarding the property or any part, item, system or equipment.",
			}),
		}
	})
	return dummySiteText
}
