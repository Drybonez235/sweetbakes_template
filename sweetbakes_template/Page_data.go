package main

import (
	"fmt"
	"html/template" // Import template.HTML
	"os"
)

// Define the PageData struct here or import it from your model package.
// For simplicity, we'll define it again for context.
type PageData struct {
	Title        string
	Description  string
	CustomHead   template.HTML
	CanonicalURL string
    Content      template.HTML
}

type GalleryPhotoData struct{
	Src string
	Alt string
}


func Make_Page_Data_Map() map[string] PageData{

Page_Data_Map := make(map[string]PageData)

social_media_meta_tags := template.HTML(`
		<meta property="og:site_name" content="Sweet Bakes Chicago">
		<meta property="og:description" content="Nut-free, allergy-friendly, and simply irresistible. Click to order from SweetBakes Chicago!">
		<meta property="og:image" content="https://www.sweetbakeschicago.com/pumkin_spice_cupcake.jpg">
		`)

Page_Data_Map["index"] = PageData{
	Title: "Sweet Bakes Chicago - Always Nut Free and Allergy Friendly",
    Description: "Sweet Bakes Chicago is a nut-free cottage bakery in Chicago. Order custom cakes and allergy-friendly baked goods with confidence. Safe & delicious!", 
  	CustomHead: (social_media_meta_tags+ `
 	<meta property="og:title" content="Always Nut Free and Allergy Friendly">
	<link href="https://fonts.googleapis.com/css2?family=Baloo+2:wght@400;700;800&family=Inter:wght@300;400;600&display=swap" rel="stylesheet">
	<!-- Google font: Chunky rounded (Baloo 2) for headings + Inter for body -->
  
<style>
    :root{
      --xmas-red: #c11b1b;
      --xmas-green: #197a35;
      --accent-brown: #8b5e3c;
      --accent-gold: #d4a054;
      --bg-cream: #fff9f1;
    }

    /* Small utility classes for colors + fonts used in markup */
    .text-xmas-red{ color:var(--xmas-red); }
    .bg-xmas-red{ background-color:var(--xmas-red); }
    .text-xmas-green{ color:var(--xmas-green); }
    .bg-xmas-green{ background-color:var(--xmas-green); }
    .text-accent-brown{ color:var(--accent-brown); }
    .text-accent-gold{ color:var(--accent-gold); }
    .bg-cream{ background-color:var(--bg-cream); }

    /* Headings: chunky rounded */
    .font-chunky { font-family: "Baloo 2", system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial; }

    /* On small screens, keep hero text readable */
    @media (max-width:640px){
      .hero-title { font-size: 2.25rem; line-height:1; }
    }
  </style>
	  `), 
  CanonicalURL: "https://www.sweetbakeschicago.com/",
  Content: make_template_html(read_file("templates/pages/christmas-index.html")),
}

Page_Data_Map["gallery"] = PageData{
	Title: "Sweet Bakes Chicago - Picture Gallery of our Extravagant Designs and Custom Cakes.",
	Description: "Explore the different cakes we have made over the years and let it inspire your next cake design!",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/gallery.html",
	Content: make_template_html(read_file("templates/pages/gallery.html")),

}

Page_Data_Map["about-us"] = PageData{
	Title: "Sweet Bakes Chicago - Our Story, Mission, and Passion for Baking.",
	Description: "Learn about the history of Sweet Bakes Chicago and our dedication to ingredients that are nut free and allergy friendly!",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/about-us.html",
	Content: make_template_html(read_file("templates/pages/about-us.html")),
}

Page_Data_Map["contact"] = PageData{
	Title: "Contact Sweet Bakes Chicago - Order Inquiry & Location.",
	Description: "Get in touch with us to start your custom order or inquire about custom cakes and baked goods.",
	CustomHead: template.HTML(social_media_meta_tags+`<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/static/prototype.forms.js" type="text/javascript"></script>
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/static/jotform.forms.js" type="text/javascript"></script>
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/js/punycode-1.4.1.min.js" type="text/javascript" defer></script>
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/js/vendor/maskedinput_5.0.9.min.js" type="text/javascript"></script>
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/js/vendor/imageinfo.js" type="text/javascript"></script>
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/file-uploader/fileuploader.js" type="text/javascript"></script>
		<!--<script src="https://cdn.jotfor.ms/s/umd/c5cc24769c5/for-form-branding-footer.js" type="text/javascript" defer></script> -->
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/js/vendor/smoothscroll.min.js" type="text/javascript"></script>
		<script src="https://cdn.jotfor.ms/s/static/1c5b315ecd6/js/errorNavigation.js" type="text/javascript"></script>
		<script type="text/javascript">	JotForm.newDefaultTheme = true;
	JotForm.extendsNewTheme = false;
	JotForm.singleProduct = false;
	JotForm.newPaymentUIForNewCreatedForms = true;
	JotForm.texts = {"confirmEmail":"E-mail does not match","pleaseWait":"Please wait...","validateEmail":"You need to validate this e-mail","confirmClearForm":"Are you sure you want to clear the form","lessThan":"Your score should be less than or equal to","incompleteFields":"There are incomplete required fields. Please complete them.","required":"This field is required.","requireOne":"At least one field required.","requireEveryRow":"Every row is required.","requireEveryCell":"Every cell is required.","email":"Enter a valid e-mail address","alphabetic":"This field can only contain letters","numeric":"This field can only contain numeric values","alphanumeric":"This field can only contain letters and numbers.","cyrillic":"This field can only contain cyrillic characters","url":"This field can only contain a valid URL","currency":"This field can only contain currency values.","fillMask":"Field value must fill mask.","uploadExtensions":"You can only upload following files:","noUploadExtensions":"File has no extension file type (e.g. .txt, .png, .jpeg)","uploadFilesize":"File size cannot be bigger than:","uploadFilesizemin":"File size cannot be smaller than:","gradingScoreError":"Score total should only be less than or equal to","inputCarretErrorA":"Input should not be less than the minimum value:","inputCarretErrorB":"Input should not be greater than the maximum value:","maxDigitsError":"The maximum digits allowed is","minCharactersError":"The number of characters should not be less than the minimum value:","maxCharactersError":"The number of characters should not be more than the maximum value:","freeEmailError":"Free email accounts are not allowed","minSelectionsError":"The minimum required number of selections is ","maxSelectionsError":"The maximum number of selections allowed is ","pastDatesDisallowed":"Date must not be in the past.","dateLimited":"This date is unavailable.","dateInvalid":"This date is not valid. The date format is {format}","dateInvalidSeparate":"This date is not valid. Enter a valid {element}.","ageVerificationError":"You must be older than {minAge} years old to submit this form.","multipleFileUploads_typeError":"{file} has invalid extension. Only {extensions} are allowed.","multipleFileUploads_sizeError":"{file} is too large, maximum file size is {sizeLimit}.","multipleFileUploads_minSizeError":"{file} is too small, minimum file size is {minSizeLimit}.","multipleFileUploads_emptyError":"{file} is empty, please select files again without it.","multipleFileUploads_uploadFailed":"File upload failed, please remove it and upload the file again.","multipleFileUploads_onLeave":"The files are being uploaded, if you leave now the upload will be cancelled.","multipleFileUploads_fileLimitError":"Only {fileLimit} file uploads allowed.","dragAndDropFilesHere_infoMessage":"Drag and drop files here","chooseAFile_infoMessage":"Choose a file","maxFileSize_infoMessage":"Max. file size","generalError":"There are errors on the form. Please fix them before continuing.","generalPageError":"There are errors on this page. Please fix them before continuing.","wordLimitError":"Too many words. The limit is","wordMinLimitError":"Too few words.  The minimum is","characterLimitError":"Too many Characters.  The limit is","characterMinLimitError":"Too few characters. The minimum is","ccInvalidNumber":"Credit Card Number is invalid.","ccInvalidCVC":"CVC number is invalid.","ccInvalidExpireDate":"Expire date is invalid.","ccInvalidExpireMonth":"Expiration month is invalid.","ccInvalidExpireYear":"Expiration year is invalid.","ccMissingDetails":"Please fill up the credit card details.","ccMissingProduct":"Please select at least one product.","ccMissingDonation":"Please enter numeric values for donation amount.","disallowDecimals":"Please enter a whole number.","restrictedDomain":"This domain is not allowed","ccDonationMinLimitError":"Minimum amount is {minAmount} {currency}","requiredLegend":"All fields marked with * are required and must be filled.","geoPermissionTitle":"Permission Denied","geoPermissionDesc":"Check your browser's privacy settings.","geoNotAvailableTitle":"Position Unavailable","geoNotAvailableDesc":"Location provider not available. Please enter the address manually.","geoTimeoutTitle":"Timeout","geoTimeoutDesc":"Please check your internet connection and try again.","selectedTime":"Selected Time","formerSelectedTime":"Former Time","cancelAppointment":"Cancel Appointment","cancelSelection":"Cancel Selection","confirmSelection":"Confirm Selection","noSlotsAvailable":"No slots available","slotUnavailable":"{time} on {date} has been selected is unavailable. Please select another slot.","multipleError":"There are {count} errors on this page. Please correct them before moving on.","oneError":"There is {count} error on this page. Please correct it before moving on.","doneMessage":"Well done! All errors are fixed.","invalidTime":"Enter a valid time","doneButton":"Done","reviewSubmitText":"Review and Submit","nextButtonText":"Next","prevButtonText":"Previous","seeErrorsButton":"See Errors","notEnoughStock":"Not enough stock for the current selection","notEnoughStock_remainedItems":"Not enough stock for the current selection ({count} items left)","soldOut":"Sold Out","justSoldOut":"Just Sold Out","selectionSoldOut":"Selection Sold Out","subProductItemsLeft":"({count} items left)","startButtonText":"START","submitButtonText":"Submit","submissionLimit":"Sorry! Only one entry is allowed. <br> Multiple submissions are disabled for this form.","reviewBackText":"Back to Form","seeAllText":"See All","progressMiddleText":"of","fieldError":"field has an error.","error":"Error"};
	JotForm.newPaymentUI = true;
	JotForm.originalLanguage = "en";
	JotForm.isFormViewTrackingAllowed = true;
	JotForm.replaceTagTest = true;
	JotForm.activeRedirect = "thanktext";
	JotForm.uploadServerURL = "https://upload.jotform.com/upload";
	JotForm.clearFieldOnHide="disable";
	JotForm.submitError="jumpToFirstError";
	window.addEventListener('DOMContentLoaded',function(){window.brandingFooter.init({"formID":252584201060042,"campaign":"powered_by_jotform_le","isCardForm":false,"isLegacyForm":true,"formLanguage":"en"})});
	JotForm.init(function(){
	/*INIT-START*/
      JotForm.setPhoneMaskingValidator( 'input_5_full', '\u0028\u0023\u0023\u0023\u0029 \u0023\u0023\u0023\u002d\u0023\u0023\u0023\u0023' );

 	JotForm.calendarMonths = ["January","February","March","April","May","June","July","August","September","October","November","December"];
 	if (!JotForm.calenderViewMonths) JotForm.calenderViewMonths = {};  JotForm.calenderViewMonths[6] = ["January","February","March","April","May","June","July","August","September","October","November","December"];
 	if (!JotForm.calenderViewDays) JotForm.calenderViewDays = {};  JotForm.calenderViewDays[6] = ["Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday","Sunday"];
 	JotForm.calendarDays = ["Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday","Sunday"];
 	JotForm.calendarOther = {"today":"Today"};
 	var languageOptions = document.querySelectorAll('#langList li'); 
 	for(var langIndex = 0; langIndex < languageOptions.length; langIndex++) { 
   languageOptions[langIndex].on('click', function(e) { setTimeout(function(){ JotForm.setCalendar("6", false, {"days":{"monday":true,"tuesday":true,"wednesday":true,"thursday":true,"friday":true,"saturday":true,"sunday":true},"future":true,"past":false,"custom":false,"ranges":false,"start":"","end":"","countSelectedDaysOnly":false}); }, 0); });
 	} 
 	JotForm.onTranslationsFetch(function() { JotForm.setCalendar("6", false, {"days":{"monday":true,"tuesday":true,"wednesday":true,"thursday":true,"friday":true,"saturday":true,"sunday":true},"future":true,"past":false,"custom":false,"ranges":false,"start":"","end":"","countSelectedDaysOnly":false}); });
	if (window.JotForm && JotForm.accessible) $('input_12').setAttribute('tabindex',0);
	if (window.JotForm && JotForm.accessible) $('input_15').setAttribute('tabindex',0);
      JotForm.alterTexts({"ageVerificationError":"You must be older than {minAge} years old to submit this form.","alphabetic":"This field can only contain letters","alphanumeric":"This field can only contain letters and numbers.","cancelAppointment":"Cancel Appointment","cancelSelection":"Cancel Selection","ccDonationMinLimitError":"Minimum amount is {minAmount} {currency}","ccInvalidCVC":"CVC number is invalid.","ccInvalidExpireDate":"Expire date is invalid.","ccInvalidExpireMonth":"Expiration month is invalid.","ccInvalidExpireYear":"Expiration year is invalid.","ccInvalidNumber":"Credit Card Number is invalid.","ccMissingDetails":"Please fill up the credit card details.","ccMissingDonation":"Please enter numeric values for donation amount.","ccMissingProduct":"Please select at least one product.","characterLimitError":"Too many Characters.  The limit is","characterMinLimitError":"Too few characters. The minimum is","chooseAFile_infoMessage":"Choose a file","confirmClearForm":"Are you sure you want to clear the form","confirmEmail":"E-mail does not match","confirmSelection":"Confirm Selection","currency":"This field can only contain currency values.","cyrillic":"This field can only contain cyrillic characters","dateInvalid":"This date is not valid. The date format is {format}","dateInvalidSeparate":"This date is not valid. Enter a valid {element}.","dateLimited":"This date is unavailable.","disallowDecimals":"Please enter a whole number.","doneButton":"Done","doneMessage":"Well done! All errors are fixed.","dragAndDropFilesHere_infoMessage":"Drag and drop files here","email":"Enter a valid e-mail address","error":"Error","fieldError":"field has an error.","fillMask":"Field value must fill mask.","formerSelectedTime":"Former Time","freeEmailError":"Free email accounts are not allowed","generalError":"There are errors on the form. Please fix them before continuing.","generalPageError":"There are errors on this page. Please fix them before continuing.","geoNotAvailableDesc":"Location provider not available. Please enter the address manually.","geoNotAvailableTitle":"Position Unavailable","geoPermissionDesc":"Check your browser's privacy settings.","geoPermissionTitle":"Permission Denied","geoTimeoutDesc":"Please check your internet connection and try again.","geoTimeoutTitle":"Timeout","gradingScoreError":"Score total should only be less than or equal to","incompleteFields":"There are incomplete required fields. Please complete them.","inputCarretErrorA":"Input should not be less than the minimum value:","inputCarretErrorB":"Input should not be greater than the maximum value:","invalidTime":"Enter a valid time","justSoldOut":"Just Sold Out","lessThan":"Your score should be less than or equal to","maxCharactersError":"The number of characters should not be more than the maximum value:","maxDigitsError":"The maximum digits allowed is","maxFileSize_infoMessage":"Max. file size","maxSelectionsError":"The maximum number of selections allowed is ","minCharactersError":"The number of characters should not be less than the minimum value:","minSelectionsError":"The minimum required number of selections is ","multipleError":"There are {count} errors on this page. Please correct them before moving on.","multipleFileUploads_emptyError":"{file} is empty, please select files again without it.","multipleFileUploads_fileLimitError":"Only {fileLimit} file uploads allowed.","multipleFileUploads_minSizeError":"{file} is too small, minimum file size is {minSizeLimit}.","multipleFileUploads_onLeave":"The files are being uploaded, if you leave now the upload will be cancelled.","multipleFileUploads_sizeError":"{file} is too large, maximum file size is {sizeLimit}.","multipleFileUploads_typeError":"{file} has invalid extension. Only {extensions} are allowed.","multipleFileUploads_uploadFailed":"File upload failed, please remove it and upload the file again.","nextButtonText":"Next","noSlotsAvailable":"No slots available","notEnoughStock":"Not enough stock for the current selection","notEnoughStock_remainedItems":"Not enough stock for the current selection ({count} items left)","noUploadExtensions":"File has no extension file type (e.g. .txt, .png, .jpeg)","numeric":"This field can only contain numeric values","oneError":"There is {count} error on this page. Please correct it before moving on.","pastDatesDisallowed":"Date must not be in the past.","pleaseWait":"Please wait...","prevButtonText":"Previous","progressMiddleText":"of","required":"This field is required.","requiredLegend":"All fields marked with * are required and must be filled.","requireEveryCell":"Every cell is required.","requireEveryRow":"Every row is required.","requireOne":"At least one field required.","restrictedDomain":"This domain is not allowed","reviewBackText":"Back to Form","reviewSubmitText":"Review and Submit","seeAllText":"See All","seeErrorsButton":"See Errors","selectedTime":"Selected Time","selectionSoldOut":"Selection Sold Out","slotUnavailable":"{time} on {date} has been selected is unavailable. Please select another slot.","soldOut":"Sold Out","startButtonText":"START","submissionLimit":"Sorry! Only one entry is allowed. &lt;br&gt; Multiple submissions are disabled for this form.","submitButtonText":"Submit","subProductItemsLeft":"({count} items left)","uploadExtensions":"You can only upload following files:","uploadFilesize":"File size cannot be bigger than:","uploadFilesizemin":"File size cannot be smaller than:","url":"This field can only contain a valid URL","validateEmail":"You need to validate this e-mail","wordLimitError":"Too many words. The limit is","wordMinLimitError":"Too few words.  The minimum is"});
      setTimeout(function() {
          JotForm.initMultipleUploads();
      }, 2);
	/*INIT-END*/
	});

   setTimeout(function() {
	JotForm.paymentExtrasOnTheFly([null,{"name":"heading","qid":"1","text":"Form","type":"control_head"},{"name":"submit2","qid":"2","text":"Submit","type":"control_button"},{"description":"","name":"name","qid":"3","text":"Name","type":"control_fullname"},{"description":"","name":"email","qid":"4","subLabel":"example@example.com","text":"Email","type":"control_email"},{"description":"","name":"phoneNumber","qid":"5","text":"Phone Number","type":"control_phone"},{"description":"","name":"dateOf","qid":"6","text":"Date of event","type":"control_datetime"},null,{"description":"","name":"fileUpload","qid":"8","subLabel":"Add all relevant pictures of designs or color choices here!","text":"File Upload","type":"control_fileupload"},{"description":"","name":"numberOf","qid":"9","subLabel":"Item 1","text":"Number of servings (e.g. 1 pie, 2 dozen cupcakes, etc)","type":"control_number"},null,{"description":"","name":"whatAre","qid":"11","subLabel":"Item 1","text":"What are you ordering? ","type":"control_dropdown"},{"description":"","mde":"No","name":"item1","qid":"12","subLabel":"Describe the flavors, colors, fillings, dietary restriction, designs, or any other customizations you would like for your item! Note: Prices may vary based on customization.","text":"Item 1 customization.","type":"control_textarea","wysiwyg":"Disable"},{"description":"","name":"whatAre13","qid":"13","subLabel":"Item 2","text":"What are you ordering? ","type":"control_dropdown"},{"description":"","name":"numberOf14","qid":"14","subLabel":"Item 1","text":"Number of servings (e.g. 1 pie, 2 dozen cupcakes, etc)","type":"control_number"},{"description":"","mde":"No","name":"item2","qid":"15","subLabel":"Describe the flavors, colors, fillings, dietary restriction, designs, or any other customizations you would like for your item! Note: Prices may vary based on customization.","text":"Item 2 customization.","type":"control_textarea","wysiwyg":"Disable"}]);}, 20); 
	</script>`),
	CanonicalURL: "https://www.sweetbakeschicago.com/contact.html",
	Content: make_template_html(read_file("templates/pages/contact.html")),
}

Page_Data_Map["macarons"] = PageData{
	Title: "Macarons - Sweet Bakes Chicago.",
	Description: "Discover our delicate and colorful French macarons, available in a variety of flavors and all nut free.",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/macarons.html",
	Content: make_template_html(read_file("templates/pages/macarons.html")),
}

Page_Data_Map["decorated-cookies"] = PageData{
	Title: "Custom Decorated Cookies - For Events & Occasions.",
	Description: "Order personalized decorated sugar cookies for parties, holidays, and corporate events. Fully customized designs and flavors available.",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/decorated-cookies.html",
	Content: make_template_html(read_file("templates/pages/decorated-cookies.html")),
}

Page_Data_Map["pies"] = PageData{
	Title: "Pies - Sweet Bakes Chicago.",
	Description: "Explore our homemade pies featuring nut free and allergy friendly ingredients.",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/pies.html",
	Content: make_template_html(read_file("templates/pages/pies.html")),
}

Page_Data_Map["donuts"] = PageData{
	Title: "Donuts - Sweet Bakes Chicago.",
	Description: "Our selection of artisan donuts and gourmet doughnuts, from classic glazed to unique, hand-dipped specialties.",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/donuts.html",
	Content: make_template_html(read_file("templates/pages/donuts.html")),
}

Page_Data_Map["pricing"] = PageData{
	Title: "Cake Pricing & Size Specifications - Sweet Bakes Chicago.",
	Description: "View our pricing guide for our custom cakes, cup cakes, and other cake creations!",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/pricing.html",
	Content: make_template_html(read_file("templates/pages/pricing.html")),
}

Page_Data_Map["flavors"] = PageData{
	Title: "Cake & Frosting Flavors - Sweet Bakes Chicago Menu Guide.",
	Description: "See our complete list of popular cake, filling, and frosting flavors to help you design your perfect custom cake or cupcake order.",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/flavors.html",
	Content: make_template_html(read_file("templates/pages/flavors.html")),
}

Page_Data_Map["traditional-cookies"] = PageData{
	Title: "Traditional Cookies - Sweet Bakes Chicago Classics.",
	Description: "Indulge in our classic, fresh-baked cookies like chocolate chip, oatmeal raisin, and snickerdoodles—perfect for any occasion.",
	CustomHead: social_media_meta_tags,
	CanonicalURL: "https://www.sweetbakeschicago.com/traditional-cookies.html",
	Content: make_template_html(read_file("templates/pages/traditional-cookies.html")),
}

Page_Data_Map["halloween-index"] = PageData{
	Title: "Sweet Bakes Chicago - Always Nut Free and Allergy Friendly",
	Description: "Sweet Bakes Chicago is a nut-free cottage bakery in Chicago. Order custom cakes and allergy-friendly baked goods with confidence. Safe & delicious!",
	CustomHead: (social_media_meta_tags+ `
  	<link href="https://fonts.googleapis.com/css2?family=Creepster&amp;display=swap" rel="stylesheet">`), 
  	CanonicalURL: "https://www.sweetbakeschicago.com",
  	Content: make_template_html(read_file("templates/pages/index.html")),

}

Page_Data_Map["valentines-index"] = PageData{
	Title: "Sweet Bakes Chicago - Always Nut Free and Allergy Friendly",
	Description: "Sweet Bakes Chicago is a nut-free cottage bakery in Chicago. Order custom cakes and allergy-friendly baked goods with confidence. Safe & delicious!",
	CustomHead: (social_media_meta_tags), 
  	CanonicalURL: "https://www.sweetbakeschicago.com",
  	Content: make_template_html(read_file("templates/pages/valentines-index.html")),

}

Page_Data_Map["christmas-index"] = PageData{
	Title: "Sweet Bakes Chicago - Always Nut Free and Allergy Friendly",
    Description: "Sweet Bakes Chicago is a nut-free cottage bakery in Chicago. Order custom cakes and allergy-friendly baked goods with confidence. Safe & delicious!", 
  	CustomHead: (social_media_meta_tags+ `
 	<link href="https://fonts.googleapis.com/css2?family=Baloo+2:wght@400;700;800&family=Inter:wght@300;400;600&display=swap" rel="stylesheet">
	<!-- Google font: Chunky rounded (Baloo 2) for headings + Inter for body -->
  
<style>
    :root{
      --xmas-red: #c11b1b;
      --xmas-green: #197a35;
      --accent-brown: #8b5e3c;
      --accent-gold: #d4a054;
      --bg-cream: #fff9f1;
      --soft-shadow: 0 10px 30px rgba(17,24,39,0.08);
    }

    /* Small utility classes for colors + fonts used in markup */
    .text-xmas-red{ color:var(--xmas-red); }
    .bg-xmas-red{ background-color:var(--xmas-red); }
    .text-xmas-green{ color:var(--xmas-green); }
    .bg-xmas-green{ background-color:var(--xmas-green); }
    .text-accent-brown{ color:var(--accent-brown); }
    .bg-accent-brown{ background-color:var(--accent-brown); }
    .text-accent-gold{ color:var(--accent-gold); }
    .bg-cream{ background-color:var(--bg-cream); }
    .card-shadow{ box-shadow:var(--soft-shadow); }

    /* Headings: chunky rounded */
    .font-chunky { font-family: "Baloo 2", system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial; }

    /* On small screens, keep hero text readable */
    @media (max-width:640px){
      .hero-title { font-size: 2.25rem; line-height:1; }
    }
  </style>
	  `), 
  CanonicalURL: "https://www.sweetbakeschicago.com/",
  Content: make_template_html(read_file("templates/pages/christmas-index.html")),
}

return Page_Data_Map
}

func read_file(file string) string{
	
	file_string, err := os.ReadFile(file)

	if err!=nil{fmt.Println("error :", err)}

	return string(file_string)
}

func make_template_html(file_string string) template.HTML{
	return template.HTML(file_string)
}

func generate_gallery_page() error{
	
	galleryData := []GalleryPhotoData{
		{
			Src: "2nd-birthday-cake.avif",
			Alt: "A two-tiered birthday cake decorated with colorful sprinkles and a '2' candle.",
		},
		{
			Src: "50th-anniversary-cake.avif",
			Alt: "An elegant multi-tiered cake for a 50th anniversary, possibly with gold accents.",
		},
		{
			Src: "baby-box-cake.avif",
			Alt: "A novelty cake shaped like a gift box with baby-themed decorations.",
		},
		{
			Src: "baby-prince-cake.avif",
			Alt: "A baby prince-themed cake, perhaps with a crown and blue or gold accents.",
		},
		{
			Src: "black-and-white-cake.avif",
			Alt: "A sophisticated black and white themed cake, possibly with geometric patterns or floral designs.",
		},
		{
			Src: "buzz-lightyear-cake.avif",
			Alt: "A Buzz Lightyear themed cake, featuring the iconic space ranger from Toy Story.",
		},
		{
			Src: "chicago-city-wedding-cake.avif",
			Alt: "A wedding cake decorated with elements inspired by the Chicago city skyline.",
		},
		{
			Src: "chucks-shoe-cake.avif",
			Alt: "A novelty cake expertly shaped and decorated to resemble a Chuck Taylor sneaker.",
		},
		{
			Src: "cop-donut-cake.avif",
			Alt: "A fun cake designed with a police officer theme, possibly featuring donuts.",
		},
		{
			Src: "cute-elephant-baby-shower-cake.avif",
			Alt: "A charming baby shower cake adorned with cute elephant decorations.",
		},
		{
			Src: "dr-seuss-cake.avif",
			Alt: "A whimsical cake inspired by Dr. Seuss, featuring bright colors and playful characters.",
		},
		{
			Src: "dragon-birthday-cake.avif",
			Alt: "An impressive birthday cake shaped like or decorated with a dragon, possibly in vibrant colors.",
		},
		{
			Src: "gold-40th-birthday-cake.avif",
			Alt: "A celebratory 40th birthday cake, elegantly decorated with gold accents.",
		},
		{
			Src: "harry-potter-sorting-hat-cake.avif",
			Alt: "A Harry Potter themed cake featuring the iconic Sorting Hat, possibly with house colors.",
		},
		{
			Src: "harry-potter-wizard-cake.avif",
			Alt: "A magical Harry Potter wizard themed cake, incorporating elements like wands or spell books.",
		},
		{
			Src: "iowa-hawkeyes-drum-cake.avif",
			Alt: "A highly detailed cake shaped like a drum, representing the Iowa Hawkeyes sports team.",
		},
		{
			Src: "marching-band-cake.avif",
			Alt: "A cake celebrating a marching band, possibly featuring musical instruments or a band uniform.",
		},
		{
			Src: "metra-cake.avif",
			Alt: "A novelty cake designed to resemble a Metra commuter train, likely for a train enthusiast.",
		},
		{
			Src: "minion-cake.avif",
			Alt: "A fun cake featuring a Minion character from Despicable Me, with its distinctive yellow color and goggles.",
		},
		{
			Src: "muppets-monster-cake.avif",
			Alt: "A cake featuring a monster character from The Muppets, likely Cookie Monster or Animal.",
		},
		{
			Src: "oh-dear-cake.avif",
			Alt: "A cute cake with a deer theme, possibly for a baby shower or nature lover.",
		},
		{
			Src: "painting-cake.avif",
			Alt: "An artistic cake designed to resemble a painting or an artist's palette, with colorful icing.",
		},
		{
			Src: "perfume-cake.avif",
			Alt: "A stylish cake shaped and decorated to look like a perfume bottle, possibly for a fashion enthusiast.",
		},
		{
			Src: "pink-bow-cake.avif",
			Alt: "A charming cake adorned with a pink bow, suitable for a feminine celebration.",
		},
		{
			Src: "pop-corn-soda-cake.avif",
			Alt: "A fun cake featuring popular movie snacks like popcorn and soda.",
		},
		{
			Src: "pyramid-cake.avif",
			Alt: "A unique cake shaped like a pyramid, possibly with ancient Egyptian-inspired details.",
		},
		{
			Src: "red-dress-cake.avif",
			Alt: "An elegant cake designed to resemble a flowing red dress, with intricate detailing.",
		},
		{
			Src: "red-tiered-dragon-cake.avif",
			Alt: "A majestic tiered cake featuring a red dragon, possibly with intricate scales and fiery details.",
		},
		{
			Src: "retirement-cake.avif",
			Alt: "A celebratory retirement cake, possibly decorated with themes of relaxation or hobbies.",
		},
		{
			Src: "retro-cake.avif",
			Alt: "A cake with a vibrant retro theme, featuring nostalgic colors and designs from past decades.",
		},
		{
			Src: "rubics-cube-cake.avif",
			Alt: "A clever cake designed to look exactly like a colorful Rubik's Cube.",
		},
		{
			Src: "sad-ice-cream-cake.avif",
			Alt: "A whimsical cake featuring a melting ice cream cone with a humorous 'sad' expression.",
		},
		{
			Src: "soccer-cake.avif",
			Alt: "A sporty cake with a soccer theme, possibly shaped like a soccer ball or featuring field markings.",
		},
		{
			Src: "sponge-bob-cake.avif",
			Alt: "A cheerful SpongeBob SquarePants themed cake, featuring the beloved character and elements from Bikini Bottom.",
		},
		{
			Src: "starwars-r2d2-cake.avif",
			Alt: "An impressive Star Wars cake designed to replicate the iconic droid R2D2.",
		},
		{
			Src: "steelers-football-cake.avif",
			Alt: "A cake celebrating the Pittsburgh Steelers football team, adorned with team colors and logos.",
		},
		{
			Src: "the-best-cake-sara-has-ever-made-says-lydia.avif",
			Alt: "A beautifully crafted cake, lauded by Lydia as the best Sara has ever made, suggesting intricate details and delicious flavor.",
		},
		{
			Src: "travel-cake.avif",
			Alt: "A cake with a travel theme, possibly featuring globes, suitcases, or landmarks.",
		},
		{
			Src: "unicorn-birthday-cake.avif",
			Alt: "A magical unicorn-themed birthday cake, often featuring pastel colors, a horn, and flowing mane details.",
		},
		{
			Src: "watermelon-pineapple-cake.avif",
			Alt: "A refreshing cake with a tropical fruit theme, featuring watermelon and pineapple designs.",
		},
		{
			Src: "wedding-rose-tiered-cake.avif",
			Alt: "A beautiful tiered wedding cake adorned with delicate rose decorations.",
		},
	}

	filename := "templates/pages/gallery.html"

	err := os.Truncate(filename, 0)
    if err != nil {
        fmt.Println(err)
    }
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err!=nil{return err}
	defer f.Close()

	_, err = f.WriteString(`<main>
    <section class="photo-grid-section p-24">
      <h2 class="text-2xl font-bold mb-4 text-center">Our Creations</h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">`)
	if err != nil {
		return err
	}


	for photo := range galleryData{
	
	photo_template := fmt.Sprintf(`
	<div class="relative group overflow-hidden rounded-lg shadow-md h-64 flex items-center justify-center">
          <img
            src="/public/gallery/%s"
            alt="%s"
            class="w-auto h-full object-contain transition-transform duration-300 group-hover:scale-110"
          />
        </div>`, galleryData[photo].Src, galleryData[photo].Alt)
 
		f.WriteString(photo_template)
	}

	f.WriteString(` </div>
    				</section>
  					</main>
				`)

	return err
}