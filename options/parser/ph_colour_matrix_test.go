package optionsparser_test

import (
	"github.com/imgproxy/imgproxy/v4/options"
	"github.com/imgproxy/imgproxy/v4/options/keys"
)

func (s *ProcessingOptionsTestSuite) TestParsePathColourMatrix() {
	for _, name := range []string{"colour_matrix", "cm"} {
		path := "/" + name + ":1.5:0:0:-64:0:1.5:0:-64:0:0:1.5:-64/plain/http://images.dev/lorem/ipsum.jpg"
		o, _, err := s.parser().ParsePath(s.T().Context(), path, nil)

		s.Require().NoError(err)
		s.Require().Equal(
			[]float64{1.5, 0, 0, -64, 0, 1.5, 0, -64, 0, 0, 1.5, -64},
			options.Get(o, keys.ColourMatrix, []float64(nil)),
		)
	}
}

func (s *ProcessingOptionsTestSuite) TestParsePathColourMatrixInvalid() {
	for _, arg := range []string{
		"1:0:0:0:0:1:0:0:0:0:1",
		"1:0:0:0:0:1:0:0:0:0:1:0:0",
		"17:0:0:0:0:1:0:0:0:0:1:0",
		"1:0:0:5000:0:1:0:0:0:0:1:0",
		"a:0:0:0:0:1:0:0:0:0:1:0",
		"NaN:0:0:0:0:1:0:0:0:0:1:0",
	} {
		path := "/colour_matrix:" + arg + "/plain/http://images.dev/lorem/ipsum.jpg"
		_, _, err := s.parser().ParsePath(s.T().Context(), path, nil)

		s.Require().Error(err, arg)
	}
}
