package database

import (
	"nd-estates-website/internal/dto"
	"sync"

	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

var dummyArticles []dto.Article
var dummyArticlesOnce sync.Once

func findTeamMemberBySlug(slug string) dto.TeamMember {
	for _, member := range getDummyTeamMembers() {
		if member.MatchesSlug(slug) {
			return member
		}
	}
	return dto.TeamMember{}
}

func getDummyArticles() []dto.Article {
	dummyArticlesOnce.Do(func() {
		dummyArticles = []dto.Article{
			{
				Title:     pp.NewText("Understanding Jersey's Property Qualifications System"),
				Slug:      pp.NewText("understanding-jerseys-property-qualifications-system"),
				Author:    pp.NewRefWithItem("nick-dodsley", findTeamMemberBySlug("nick-dodsley")),
				Banner:    pp.NewImage("@/lib/img/articles/qualifications-banner.jpg"),
				Thumbnail: pp.NewImage("@/lib/img/articles/qualifications-thumb.jpg"),
				Body: pp.NewRichText([]string{
					"Jersey's housing qualifications system is unique and can be confusing for those new to the island. Understanding the different categories is essential before beginning your property search.",
					"The system is designed to manage the island's limited housing stock and ensure residents have access to appropriate accommodation. Properties are generally divided into 'qualified' and 'non-qualified' categories.",
					"Qualified housing is available to those who have lived in Jersey for a certain period or meet specific criteria. Non-qualified housing is open to all residents regardless of their length of residency.",
					"If you're unsure about your housing status or which properties you're eligible to purchase or rent, our team at ND Estates can guide you through the process and help you find suitable options.",
				}),
			},
			{
				Title:     pp.NewText("Top Tips for First-Time Buyers in Jersey"),
				Slug:      pp.NewText("top-tips-for-first-time-buyers-in-jersey"),
				Author:    pp.NewRefWithItem("jo-dodsley", findTeamMemberBySlug("jo-dodsley")),
				Banner:    pp.NewImage("@/lib/img/articles/first-time-buyers-banner.jpg"),
				Thumbnail: pp.NewImage("@/lib/img/articles/first-time-buyers-thumb.jpg"),
				Body: pp.NewRichText([]string{
					"Buying your first property is an exciting milestone, but it can also feel overwhelming. Here are our top tips to help first-time buyers navigate the Jersey property market.",
					"Start by getting your finances in order. Speak to a mortgage adviser early in the process to understand how much you can borrow and what deposit you'll need. Jersey has several local banks and lenders who understand the island's unique market.",
					"Consider your priorities carefully. Location, property type, and proximity to schools or work are all important factors. Make a list of must-haves versus nice-to-haves to help narrow your search.",
					"Don't rush the process. Take time to view multiple properties and get a feel for different parishes. Each area of Jersey has its own character and community.",
					"Finally, work with a local estate agent who knows the market inside out. At ND Estates, we pride ourselves on providing honest, straightforward advice to help you find your perfect first home.",
				}),
			},
			{
				Title:     pp.NewText("The Benefits of Professional Property Management"),
				Slug:      pp.NewText("benefits-of-professional-property-management"),
				Author:    pp.NewRefWithItem("ailsa-trevor", findTeamMemberBySlug("ailsa-trevor")),
				Banner:    pp.NewImage("@/lib/img/articles/property-management-banner.jpg"),
				Thumbnail: pp.NewImage("@/lib/img/articles/property-management-thumb.jpg"),
				Body: pp.NewRichText([]string{
					"Whether you're a landlord with one property or a portfolio of rentals, professional property management can make a significant difference to your investment's success.",
					"One of the primary benefits is time savings. Managing a rental property involves responding to tenant queries, arranging maintenance, conducting inspections, and handling administrative tasks. A property management company takes care of all this on your behalf.",
					"Professional managers also have established relationships with reliable tradespeople, often securing better rates for repairs and maintenance. This can save you money in the long run while ensuring quality work.",
					"Compliance is another crucial area. Jersey's rental regulations require landlords to meet specific standards. A professional manager stays up to date with these requirements, helping you avoid potential legal issues.",
					"At ND Property Management, we offer comprehensive services tailored to landlords' needs, from tenant finding to full management. Contact us to learn how we can help maximise your property investment.",
				}),
			},
			{
				Title:     pp.NewText("Preparing Your Home for Sale: A Complete Guide"),
				Slug:      pp.NewText("preparing-your-home-for-sale-complete-guide"),
				Author:    pp.NewRefWithItem("nick-dodsley", findTeamMemberBySlug("nick-dodsley")),
				Banner:    pp.NewImage("@/lib/img/articles/home-sale-banner.jpg"),
				Thumbnail: pp.NewImage("@/lib/img/articles/home-sale-thumb.jpg"),
				Body: pp.NewRichText([]string{
					"First impressions matter when selling your home. Taking the time to prepare your property properly can help achieve a faster sale at a better price.",
					"Start with decluttering. Remove personal items and excess furniture to make rooms feel more spacious. Potential buyers need to envision themselves living in the space, so neutral presentation works best.",
					"Address any minor repairs you've been putting off. Dripping taps, squeaky doors, and chipped paint might seem small, but they can create a negative impression. A well-maintained home suggests it has been cared for.",
					"Kerb appeal is vital. The exterior of your home is the first thing buyers see. Ensure the garden is tidy, the front door looks welcoming, and windows are clean.",
					"Consider professional photography. Quality images are essential for online listings and can significantly increase interest in your property. At ND Estates, we offer professional photography and 360-degree virtual tours as part of our marketing package.",
					"Finally, be flexible with viewings. The more accessible your property is to potential buyers, the more interest you'll generate. We recommend keeping your home viewing-ready throughout the marketing period.",
				}),
			},
			{
				Title:     pp.NewText("Jersey Property Market Update: What to Expect This Year"),
				Slug:      pp.NewText("jersey-property-market-update-what-to-expect"),
				Author:    pp.NewRefWithItem("jo-dodsley", findTeamMemberBySlug("jo-dodsley")),
				Banner:    pp.NewImage("@/lib/img/articles/market-update-banner.jpg"),
				Thumbnail: pp.NewImage("@/lib/img/articles/market-update-thumb.jpg"),
				Body: pp.NewRichText([]string{
					"The Jersey property market continues to show resilience, with sustained demand across both sales and lettings. Here's our overview of current trends and what buyers and sellers can expect.",
					"Demand for family homes remains strong, particularly in popular parishes like St Brelade, Grouville, and St Peter. Properties with outdoor space continue to command premium prices following changing lifestyle priorities.",
					"The rental market is experiencing high demand with limited stock, leading to competitive conditions for tenants. Landlords are seeing strong returns, though quality properties at reasonable rents remain sought after.",
					"For sellers, it's still a good time to come to market, though realistic pricing is key. Properties priced correctly from the outset are achieving successful sales, while overpriced homes tend to linger.",
					"First-time buyers face challenges with affordability, but various schemes and support options are available. Speaking to a mortgage adviser about available options is strongly recommended.",
					"At ND Estates, we monitor market conditions closely to provide our clients with accurate, up-to-date advice. Whether you're buying, selling, or letting, we're here to help you navigate the market successfully.",
				}),
			},
		}
	})
	return dummyArticles
}
