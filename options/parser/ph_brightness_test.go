package optionsparser_test

import "github.com/imgproxy/imgproxy/v4/options/keys"

func (s *ProcessingOptionsTestSuite) TestParsePathBrightness() {
	for _, name := range []string{"brightness", "br"} {
		path := "/" + name + ":-25.6/plain/http://images.dev/lorem/ipsum.jpg"
		o, _, err := s.parser().ParsePath(s.T().Context(), path, nil)

		s.Require().NoError(err)
		s.Require().InDelta(-25.6, o.GetFloat(keys.Brightness, 0.0), 0.0001)
	}
}

func (s *ProcessingOptionsTestSuite) TestParsePathBrightnessInvalid() {
	for _, arg := range []string{"256", "-255.5", "abc", "1:2"} {
		path := "/brightness:" + arg + "/plain/http://images.dev/lorem/ipsum.jpg"
		_, _, err := s.parser().ParsePath(s.T().Context(), path, nil)

		s.Require().Error(err, arg)
	}
}
