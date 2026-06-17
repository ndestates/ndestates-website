package database

import (
	"nd-estates-website/internal/dto"
	"sync"

	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

var dummyTeamMembers []dto.TeamMember
var dummyTeamMembersOnce sync.Once

func getDummyTeamMembers() []dto.TeamMember {
	dummyTeamMembersOnce.Do(func() {
		dummyTeamMembers = []dto.TeamMember{
			{
				FirstName:   pp.NewText("Nick"),
				LastName:    pp.NewText("Dodsley, MNAEA, MARLA"),
				Slug:        pp.NewText("nick-dodsley"),
				JobTitle:    pp.NewText("Director"),
				Image:       pp.NewImage("@/lib/img/team/nick.jpg"),
				Email:       pp.NewEmail("nick@ndestates.com"),
				PhoneNumber: pp.NewText("07700712345"),
				Bio: pp.NewRichText([]string{
					"Nick is the owner and founder of ND Estates, which he founded in 2009. He plays an active role in the business, attending valuations, viewings and dealing with the admin side of the company and has extensive knowledge of the local residential property market.",
					"Nick was formerly a conveyancer working in the local legal industry. He worked actively in conveyancing, starting his career as a very young junior in 1981, dealing with residential, commercial and contract leases of commercial property, and finishing full-time in conveyancing in 2009 before actively freelancing until 2017.",
					"Nick was president of the Jersey Estate Agents Association from 2021 to 2024. He remains keen to see more professionalism among Estate Agents and that agents in Jersey have a good working knowledge of all the processes involved in a property transaction.",
					"On the technology side, Nick has a hands-on approach to the company website and the processes behind our automated systems. He has worked in all sections of the business, sales, lettings and management, so he understands all roles from the ground up.",
					"Nick is also a Director of our associated business, ND Property Management, which specialises in Block Management of Residential Property.",
				}),
				Expandable: pp.NewBoolean(true),
			},
			{
				FirstName:   pp.NewText("Jo"),
				LastName:    pp.NewText("Dodsley"),
				Slug:        pp.NewText("jo-dodsley"),
				JobTitle:    pp.NewText("Director"),
				Image:       pp.NewImage("@/lib/img/team/jo.jpg"),
				Email:       pp.NewEmail("jo@ndestates.com"),
				PhoneNumber: pp.NewText("07700712345"),
				Bio: pp.NewRichText([]string{
					"Nick's sister joined the business in April 2014 and is a Director of ND Holdings Limited (owner of ND Estates) effective from the 1st May 2014. She has a wealth of experience in the local finance industry and is now following a career change into the property world.",
					"Jo is also Managing Director of ND Property Management.",
				}),
			},
			{
				FirstName:   pp.NewText("Joyce"),
				LastName:    pp.NewText("Dodsley"),
				Slug:        pp.NewText("joyce-dodsley"),
				JobTitle:    pp.NewText("Sales & Lettings Agent"),
				Image:       pp.NewImage("@/lib/img/team/joyce.jpg"),
				Email:       pp.NewEmail("joyce@ndestates.com"),
				PhoneNumber: pp.NewText("07700712345"),
				Bio: pp.NewRichText([]string{
					"Joyce has joined her husband Nick, and her sister-in-law Jo, in the family business following a career in Nursing and after that in administration. Joyce already has a good working knowledge of the business and joined us in September 2022. Joyce assists with all aspects of the business and also conducts both sales and lettings viewings. Joyce works principally with Nick.",
				}),
			},
			{
				FirstName:   pp.NewText("Ailsa"),
				LastName:    pp.NewText("Trevor"),
				Slug:        pp.NewText("ailsa-trevor"),
				JobTitle:    pp.NewText("Lettings & Management"),
				Image:       pp.NewImage("@/lib/img/team/ailsa.jpg"),
				Email:       pp.NewEmail("ailsa@ndestates.com"),
				PhoneNumber: pp.NewText("07700712345"),
				Bio: pp.NewRichText([]string{
					"Ailsa joined us in October 2019 in our Lettings & Management Department. She has specialised in Lettings for over 10 years and is well known in the local lettings market. Ailsa is pursuing the ARLA Propertymark Level 3 Exam in Lettings.",
				}),
			},
			{
				FirstName:   pp.NewText("Wendy"),
				LastName:    pp.NewText("Cullinane"),
				Slug:        pp.NewText("wendy-cullinane"),
				JobTitle:    pp.NewText("Receptionist & Admin"),
				Image:       pp.NewImage("@/lib/img/team/wendy.jpg"),
				Email:       pp.NewEmail("wendy@ndestates.com"),
				PhoneNumber: pp.NewText("07700712345"),
				Bio: pp.NewRichText([]string{
					"Wendy joined us in 2020 and is our front of house reception and provides admin services for ND Estates as well as ND Property Management Limited.",
				}),
			},
			{
				FirstName:   pp.NewText("Rob"),
				LastName:    pp.NewText("Widlinski"),
				Slug:        pp.NewText("rob-widlinski"),
				JobTitle:    pp.NewText("Marketing & Photography"),
				Image:       pp.NewImage("@/lib/img/team/rob.jpg"),
				Email:       pp.NewEmail("rob@ndestates.com"),
				PhoneNumber: pp.NewText("07700712345"),
				Bio: pp.NewRichText([]string{
					"Rob joined us in September 2018 as our Marketing & Brand assistant. He also conducts the photography, graphics and animation side of our marketing. In addition to his marketing skills, he is our Drone operator and creates all our 360 tours for each of our marketed properties.",
					"Rob also assists in the administration of our website. He is pursuing his Propertymark exams as a client-facing member of our team.",
				}),
			},
		}
	})
	return dummyTeamMembers
}
